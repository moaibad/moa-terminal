package files

import (
	"bytes"
	"context"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/proto"
)

// maxEntries bounds one listing (files plus folders).
const maxEntries = 20000

const gitBudget = 10 * time.Second

// skipDirs are never walked into (besides hidden folders): build output and
// dependencies nobody @-mentions, and which can be huge.
var skipDirs = map[string]bool{
	"node_modules": true, "dist": true, "build": true, "bin": true, "obj": true,
	".venv": true, "vendor": true, ".git": true,
}

// List returns the project's files and folders, relative with forward
// slashes. It prefers git (fast, honours .gitignore) and falls back to a
// bounded walk outside a repository. Nothing is written in the folder.
func List(ctx context.Context, dir string) ([]proto.FileEntry, string) {
	if paths, ok := gitFiles(ctx, dir); ok {
		return withDirs(paths), "git"
	}
	return walk(dir), "walk"
}

func gitFiles(ctx context.Context, dir string) ([]string, bool) {
	env := launcher.UserEnv()
	git, err := launcher.Resolve("git", "", env)
	if err != nil {
		return nil, false
	}
	// No index refresh or other lock taking: listing must not write.
	env.Set("GIT_OPTIONAL_LOCKS", "0")
	ctx, cancel := context.WithTimeout(ctx, gitBudget)
	defer cancel()
	cmd := launcher.Exec(ctx, git, []string{"ls-files", "--cached", "--others", "--exclude-standard", "-z"}, env, dir)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := launcher.Run(cmd); err != nil {
		return nil, false // not a repository, or no git
	}
	var paths []string
	seen := map[string]bool{}
	for _, p := range strings.Split(out.String(), "\x00") {
		p = strings.TrimPrefix(filepath.ToSlash(p), "./")
		// ls-files lists a file once per conflict stage.
		if p == "" || seen[p] || strings.HasPrefix(p, "../") {
			continue
		}
		seen[p] = true
		paths = append(paths, p)
		if len(paths) >= maxEntries {
			break
		}
	}
	return paths, true
}

// withDirs adds every parent folder of the listed files.
func withDirs(paths []string) []proto.FileEntry {
	dirs := map[string]bool{}
	out := make([]proto.FileEntry, 0, len(paths))
	for _, p := range paths {
		out = append(out, proto.FileEntry{Path: p})
		for d := pathDir(p); d != "" && !dirs[d]; d = pathDir(d) {
			dirs[d] = true
		}
	}
	for d := range dirs {
		out = append(out, proto.FileEntry{Path: d, Dir: true})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func pathDir(p string) string {
	if i := strings.LastIndexByte(p, '/'); i > 0 {
		return p[:i]
	}
	return ""
}

// walk lists dir without git: no hidden or skipped folders, no links
// followed, at most maxEntries entries.
func walk(root string) []proto.FileEntry {
	var out []proto.FileEntry
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && path != root {
				return fs.SkipDir
			}
			return nil
		}
		if path == root {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if skipDirs[name] || strings.HasPrefix(name, ".") {
				return fs.SkipDir
			}
		} else if !d.Type().IsRegular() {
			return nil // links, junctions, devices
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		out = append(out, proto.FileEntry{Path: filepath.ToSlash(rel), Dir: d.IsDir()})
		if len(out) >= maxEntries {
			return fs.SkipAll
		}
		return nil
	})
	return out
}
