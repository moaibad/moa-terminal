package claude

import (
	"encoding/json"

	"moa/core/providers"
	"moa/proto"
)

const maxOutput = providers.MaxToolOutput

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
}

// toolBlock builds a friendly title so the chat reads "Membaca x.go" rather
// than a raw tool name + JSON.
func toolBlock(id, name string, raw json.RawMessage) *proto.ToolBlock {
	var in toolInput
	_ = json.Unmarshal(raw, &in)
	t := &proto.ToolBlock{ID: id, Name: name, Title: name, Status: "running", Input: providers.Truncate(providers.PrettyJSON(raw), providers.MaxToolInput)}
	file := in.FilePath
	if file == "" {
		file = in.Path
	}
	switch name {
	case "Read":
		t.Title = "Membaca " + file
	case "Edit", "MultiEdit":
		t.Title = "Mengedit " + file
		t.Diff = &proto.Diff{File: file, Old: providers.Truncate(in.OldString, providers.MaxToolOutput), New: providers.Truncate(in.NewString, providers.MaxToolOutput)}
	case "Write":
		t.Title = "Menulis " + file
		t.Diff = &proto.Diff{File: file, New: providers.Truncate(in.Content, providers.MaxToolOutput)}
	case "Bash", "PowerShell":
		t.Title = "Menjalankan " + providers.FirstLine(in.Command, 80)
	case "Grep":
		t.Title = "Mencari \"" + in.Pattern + "\""
	case "Glob":
		t.Title = "Mencari file " + in.Pattern
	case "WebFetch":
		t.Title = "Membuka " + in.URL
	case "WebSearch":
		t.Title = "Mencari di web: " + in.Query
	case "Task", "Agent":
		t.Title = "Agent: " + in.Description
	case "TodoWrite":
		t.Title = "Memperbarui daftar tugas"
	case "AskUserQuestion":
		t.Title = "Bertanya"
		if len(in.Questions) > 0 {
			t.Title = "Bertanya: " + in.Questions[0].Question
		}
	case "ExitPlanMode":
		t.Title = "Rencana siap untuk disetujui"
	}
	return t
}
