package claude

import (
	"encoding/json"
	"regexp"
	"strings"

	"moa/core/providers"
	"moa/proto"
)

const maxOutput = providers.MaxToolOutput

// maxPlan bounds a plan shown as markdown: a plan is the point of the card,
// so it gets more room than a tool's output.
const maxPlan = 20000

// maxDiffLines bounds the hunks one tool carries.
const maxDiffLines = 400

func truncate(s string, n int) string { return providers.Truncate(s, n) }

type toolInput struct {
	FilePath    string `json:"file_path"`
	Path        string `json:"path"`
	Command     string `json:"command"`
	Pattern     string `json:"pattern"`
	URL         string `json:"url"`
	Query       string `json:"query"`
	Description string `json:"description"`
	OldString   string `json:"old_string"`
	NewString   string `json:"new_string"`
	Content     string `json:"content"`
	Plan        string `json:"plan"`
	Questions   []struct {
		Question string `json:"question"`
	} `json:"questions"`
	Edits []struct {
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
	} `json:"edits"`
	Todos []struct {
		Content string `json:"content"`
		Status  string `json:"status"`
	} `json:"todos"`
}

// toolBlock builds a friendly title so the chat reads "Reading x.go" rather
// than a raw tool name + JSON.
func toolBlock(id, name string, raw json.RawMessage) *proto.ToolBlock {
	var in toolInput
	_ = decodeTolerant(raw, &in)
	t := &proto.ToolBlock{ID: id, Name: name, Title: name, Status: "running", Input: providers.Truncate(providers.PrettyJSON(raw), providers.MaxToolInput)}
	file := in.FilePath
	if file == "" {
		file = in.Path
	}
	switch name {
	case "Read":
		t.Title, t.Detail = "Reading "+file, file
	case "Edit":
		t.Title, t.Detail = "Editing "+file, file
		t.Diff = &proto.Diff{File: file, Old: providers.Truncate(in.OldString, providers.MaxToolOutput), New: providers.Truncate(in.NewString, providers.MaxToolOutput)}
	case "MultiEdit":
		t.Title, t.Detail = "Editing "+file, file
		t.Diff = editsDiff(file, in.Edits)
	case "Write":
		t.Title, t.Detail = "Writing "+file, file
		t.Diff = &proto.Diff{File: file, New: providers.Truncate(in.Content, providers.MaxToolOutput)}
	case "Bash", "PowerShell":
		// The description says why; the command itself is the detail.
		t.Title = "Running " + providers.FirstLine(in.Command, 80)
		if d := providers.FirstLine(in.Description, 100); d != "" {
			t.Title, t.Note = d, d
		}
		t.Detail = providers.FirstLine(in.Command, 120)
		t.Input = providers.Truncate(in.Command, providers.MaxToolInput)
	case "Grep":
		t.Title, t.Detail = "Searching \""+in.Pattern+"\"", in.Pattern
	case "Glob":
		t.Title, t.Detail = "Finding files "+in.Pattern, in.Pattern
	case "WebFetch":
		t.Title, t.Detail = "Opening "+in.URL, in.URL
	case "WebSearch":
		t.Title, t.Detail = "Searching the web: "+in.Query, in.Query
	case "Task", "Agent":
		t.Title, t.Detail = "Agent: "+in.Description, in.Description
		t.Format = "markdown"
	case "TodoWrite":
		t.Title = "Updating the to-do list"
		for _, td := range in.Todos {
			t.Todos = append(t.Todos, proto.TodoItem{Text: td.Content, Status: td.Status})
		}
		if len(t.Todos) > 0 {
			t.Input = ""
		}
	case "AskUserQuestion":
		t.Title = "Asking"
		if len(in.Questions) > 0 {
			t.Title = "Asking: " + in.Questions[0].Question
		}
	case "ExitPlanMode":
		t.Title = "Plan ready for approval"
		if strings.TrimSpace(in.Plan) != "" {
			t.Plan = providers.Truncate(in.Plan, maxPlan)
			t.Input = ""
		}
	default:
		if title, ok := mcpTitle(name); ok {
			t.Title = title
		}
	}
	return t
}

var hexIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// mcpTitle turns "mcp__Server_Name__tool_name" into "Server Name · tool
// name". A server named by a bare id says nothing, so only the tool shows.
func mcpTitle(name string) (string, bool) {
	rest, ok := strings.CutPrefix(name, "mcp__")
	if !ok {
		return "", false
	}
	server, tool, ok := strings.Cut(rest, "__")
	if !ok || tool == "" {
		return "", false
	}
	words := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "_", " ")), " ") }
	if server == "" || hexIDRe.MatchString(server) {
		return words(tool), true
	}
	return words(server) + " · " + words(tool), true
}

// editsDiff shows a MultiEdit's edits as hunks without line numbers (the
// input doesn't say where they are; the result's patch will).
func editsDiff(file string, edits []struct {
	OldString string `json:"old_string"`
	NewString string `json:"new_string"`
}) *proto.Diff {
	d := &proto.Diff{File: file}
	lines := 0
	for _, e := range edits {
		var h proto.DiffHunk
		for _, l := range splitLines(e.OldString) {
			h.Lines = append(h.Lines, "-"+l)
		}
		for _, l := range splitLines(e.NewString) {
			h.Lines = append(h.Lines, "+"+l)
		}
		if lines+len(h.Lines) > maxDiffLines {
			d.Truncated = true
			break
		}
		lines += len(h.Lines)
		d.Hunks = append(d.Hunks, h)
	}
	return d
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// toolResult is the part of a record's toolUseResult the chat uses; it is
// an object for most tools and a plain string for some errors.
type toolResult struct {
	FilePath        string `json:"filePath"`
	StructuredPatch []struct {
		OldStart int      `json:"oldStart"`
		NewStart int      `json:"newStart"`
		Lines    []string `json:"lines"`
	} `json:"structuredPatch"`
}

// applyResult upgrades a finished edit's diff to the patch claude applied,
// with real line numbers and context.
func applyResult(t *proto.ToolBlock, raw json.RawMessage) {
	if t.Diff == nil || len(raw) == 0 {
		return
	}
	var r toolResult
	if !decodeTolerant(raw, &r) || len(r.StructuredPatch) == 0 {
		return
	}
	d := &proto.Diff{File: t.Diff.File}
	if d.File == "" {
		d.File = r.FilePath
	}
	lines := 0
	for _, h := range r.StructuredPatch {
		ls := h.Lines
		if left := maxDiffLines - lines; len(ls) > left {
			ls, d.Truncated = ls[:left], true
		}
		if len(ls) > 0 {
			d.Hunks = append(d.Hunks, proto.DiffHunk{OldStart: h.OldStart, NewStart: h.NewStart, Lines: ls})
		}
		lines += len(ls)
		if d.Truncated {
			break
		}
	}
	if len(d.Hunks) > 0 {
		t.Diff = d // a new value: published snapshots still hold the old one
	}
}
