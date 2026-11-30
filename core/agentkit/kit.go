// Package agentkit is the catalogue of what moa itself lets a session's
// agent do inside the app (today: the Browser pane). An agent only knows
// about a tool moa tells it about, so every tool describes itself once here
// and the catalogue is rendered into the agent's system prompt at launch.
//
// agentkit imports no domain: each domain hands over its own Tool and the
// catalogue is assembled in cmd/moa_daemon/modules.go, so deleting a domain
// folder takes its line with it.
package agentkit

import "strings"

// Tool is one capability moa offers agents, reached as a
// `moa_daemon <Name> …` command.
type Tool struct {
	Name string
	// Summary is the one line that says what the tool is for.
	Summary string
	// Usage is the command's full help, printed by `--help` and given to
	// the agent. One text, so the two can never drift apart.
	Usage string
	// NeedsWindow marks a tool that only works while moa's window is open.
	NeedsWindow bool
}

// Note is something moa tells an agent that is not a command: how what the
// user attaches in moa reaches it, say. A domain describes it once, like a
// Tool.
type Note struct {
	Title string
	Body  string
}

// Kit is the tools moa offers and the notes that go with them, in the order
// they were given.
type Kit struct {
	tools []Tool
	notes []Note
}

// New builds the catalogue. A kit with no tools renders no instructions.
func New(tools ...Tool) Kit {
	return Kit{tools: append([]Tool(nil), tools...)}
}

// WithNotes adds notes, rendered before the tools.
func (k Kit) WithNotes(notes ...Note) Kit {
	k.notes = append(append([]Note(nil), k.notes...), notes...)
	return k
}

// Tools lists the catalogue.
func (k Kit) Tools() []Tool { return append([]Tool(nil), k.tools...) }

// windowNote is the one sentence a NeedsWindow tool adds, written once so
// `--help` and the agent's instructions can never word it differently.
const windowNote = "moa's window must be open: the pane lives there."

// Help is what `moa_daemon <name> --help` prints, and what the agent's
// instructions carry. One text, so the two never drift apart.
func (t Tool) Help() string {
	h := strings.TrimRight(t.Usage, "\n")
	if t.NeedsWindow {
		if h != "" {
			h += "\n\n"
		}
		h += windowNote
	}
	return h
}
