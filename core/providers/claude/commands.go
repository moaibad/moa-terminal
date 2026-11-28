package claude

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"

	"moa/core/providers"
	"moa/proto"
)

// builtinCommands are Claude Code commands moa is confident exist, with
// descriptions. Written by hand: claude's own list (probe.go) has names only
// and leaves out the interactive commands (/help, /resume, /permissions...).
var builtinCommands = []proto.CommandOption{
	{Name: "add-dir", Description: "Add another working folder"},
	{Name: "agents", Description: "Manage subagents"},
	{Name: "clear", Description: "Start a new conversation"},
	{Name: "compact", Description: "Summarize the conversation to free context"},
	{Name: "config", Description: "Open settings"},
	{Name: "context", Description: "Show context usage"},
	{Name: "cost", Description: "Show token usage and cost"},
	{Name: "doctor", Description: "Check the installation"},
	{Name: "effort", Description: "Set the reasoning effort"},
	{Name: "export", Description: "Export the conversation"},
	{Name: "help", Description: "Show help and commands"},
	{Name: "hooks", Description: "Manage hooks"},
	{Name: "init", Description: "Create a CLAUDE.md for the project"},
	{Name: "mcp", Description: "Manage MCP servers"},
	{Name: "memory", Description: "Edit memory files"},
	{Name: "model", Description: "Choose the model"},
	{Name: "permissions", Description: "Manage tool permissions"},
	{Name: "plan", Description: "Switch to plan mode"},
	{Name: "rename", Description: "Rename the conversation"},
	{Name: "resume", Description: "Resume a past conversation"},
	{Name: "review", Description: "Review a pull request"},
	{Name: "status", Description: "Show version, model and account"},
}

const (
	// Bounds on what one listing reads: these folders are the user's and
	// could hold anything.
	maxCommandFiles = 500
	maxCommandDepth = 4
	maxHeadBytes    = 8 << 10
	maxDescription  = 160
)

// claudeDir is claude's data folder: CLAUDE_CONFIG_DIR, else ~/.claude.
func (p *Provider) claudeDir() string { return filepath.Dir(p.projectsRoot()) }

// ListCommands reads custom commands and skills (read-only), adds the
// built-ins, then what claude itself lists for the folder (plugins, skills
// and commands moa doesn't know), which carries no descriptions. Built-ins
// come first: claude keeps its own command when a custom one has the same
// name. Without claude's list (still running, failed) the rest is returned
// with the error, so the commands module doesn't cache it.
func (p *Provider) ListCommands(ctx context.Context, ref providers.SessionRef) ([]proto.CommandOption, error) {
	out := append([]proto.CommandOption{}, withSource(builtinCommands, "built-in")...)
	if ref.ProjectDir != "" {
		out = append(out, customCommands(filepath.Join(ref.ProjectDir, ".claude", "commands"), "project")...)
		out = append(out, skills(filepath.Join(ref.ProjectDir, ".claude", "skills"))...)
	}
	home := p.claudeDir()
	out = append(out, customCommands(filepath.Join(home, "commands"), "user")...)
	out = append(out, skills(filepath.Join(home, "skills"))...)
	if ref.ProjectDir == "" {
		return out, nil
	}
	probed, err := p.probedCommands(ctx, ref.ProjectDir)
	return append(out, probed...), err
}

func withSource(in []proto.CommandOption, source string) []proto.CommandOption {
	out := make([]proto.CommandOption, len(in))
	for i, c := range in {
		c.Source = source
		out[i] = c
	}
	return out
}

// customCommands lists dir/**/*.md, named by file; a subfolder goes into
// Source ("project:frontend").
func customCommands(dir, source string) []proto.CommandOption {
	var out []proto.CommandOption
	n := 0
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil {
			return nil
		}
		if d.IsDir() {
			if rel != "." && strings.Count(rel, string(filepath.Separator)) >= maxCommandDepth {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		if n++; n > maxCommandFiles {
			return fs.SkipAll
		}
		// Claude Code names a command by its file only: a subfolder shows
		// in the description ("(project:frontend)"), not in the name.
		rel = filepath.ToSlash(rel)
		name := strings.TrimSuffix(pathpkg.Base(rel), pathpkg.Ext(rel))
		if name == "" {
			return nil
		}
		src := source
		if sub := pathpkg.Dir(rel); sub != "." {
			src = source + ":" + strings.ReplaceAll(sub, "/", ":")
		}
		fm, body := readFrontmatter(path)
		desc := fm["description"]
		if desc == "" {
			desc = firstLine(body)
		}
		out = append(out, proto.CommandOption{Name: name, Description: clip(desc), Source: src})
		return nil
	})
	return out
}

// skills lists dir/*/SKILL.md.
func skills(dir string) []proto.CommandOption {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []proto.CommandOption
	for i, e := range entries {
		if i >= maxCommandFiles {
			break
		}
		if !e.IsDir() {
			continue
		}
		fm, body := readFrontmatter(filepath.Join(dir, e.Name(), "SKILL.md"))
		if fm == nil && body == "" {
			continue // no SKILL.md
		}
		name := strings.TrimSpace(fm["name"])
		if name == "" || strings.ContainsAny(name, " \t/") {
			name = e.Name()
		}
		desc := fm["description"]
		if desc == "" {
			desc = firstLine(body)
		}
		out = append(out, proto.CommandOption{Name: name, Description: clip(desc), Source: "skill"})
	}
	return out
}

// readFrontmatter reads the head of a markdown file: its YAML frontmatter as
// flat key/values (only what a description needs, not full YAML) and the
// text after it. A missing file gives (nil, "").
func readFrontmatter(path string) (map[string]string, string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, ""
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, maxHeadBytes))
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}) // a UTF-8 BOM
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	fm := map[string]string{}
	if !strings.HasPrefix(text, "---\n") {
		return fm, text
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return fm, text
	}
	head, body := rest[:end], rest[end+4:]
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = ""
	}
	lines := strings.Split(head, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if v == "" || v == ">" || v == "|" || v == ">-" || v == "|-" {
			// A block value: its indented lines, joined.
			var parts []string
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], " ") {
				i++
				parts = append(parts, strings.TrimSpace(lines[i]))
			}
			v = strings.Join(parts, " ")
		}
		fm[k] = unquote(v)
	}
	return fm, body
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

// firstLine is the first non-empty line, without a heading's #s.
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "#"))
		if l != "" {
			return l
		}
	}
	return ""
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxDescription {
		return string(r[:maxDescription-1]) + "…"
	}
	return s
}
