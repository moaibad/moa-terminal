package claude

import (
	"encoding/json"
	"regexp"
	"strings"

	"moa/proto"
)

// maxNotice bounds a notice's body (a compaction summary can be long).
const maxNotice = 20000

func (st *transcriptState) apply(line []byte) {
	if len(line) == 0 {
		return
	}
	var e rawEntry
	if !decodeTolerant(line, &e) || e.IsSidechain {
		return
	}
	if st.chain.link(e) {
		st.dirty = true
	}
	switch e.Type {
	case "user":
		if e.IsMeta {
			return
		}
		st.applyUser(e)
	case "assistant":
		st.applyAssistant(e)
	case "attachment":
		st.applyAttachment(e)
	case "system":
		st.applySystem(e)
	}
}

func (st *transcriptState) applyUser(e rawEntry) {
	if e.IsCompact {
		var s string
		_ = json.Unmarshal(e.Message.Content, &s)
		st.compactSummary(e, s)
		return
	}
	if _, ok := decodeBlocks(e.Message.Content); !ok {
		var s string
		if json.Unmarshal(e.Message.Content, &s) == nil {
			st.userString(e, s)
		}
		return
	}
	st.userContent(e, e.Message.Content)
}

// userContent handles a content array: the user's text and images, and
// the results of the tools the agent ran.
func (st *transcriptState) userContent(e rawEntry, content json.RawMessage) {
	blocks, _ := decodeBlocks(content)
	userImgs, toolImgs := st.registerImages(e, content)
	var texts []string
	interrupted := false
	for _, b := range blocks {
		switch b.Type {
		case "tool_result":
			if t := st.tools[b.ToolUseID]; t != nil {
				t.Output = truncate(contentText(b.Content), maxOutput)
				t.Status = "done"
				if b.IsError {
					t.Status = "error"
				}
				if imgs := toolImgs[b.ToolUseID]; len(imgs) > 0 {
					t.Images = imgs
				}
				applyResult(t, e.ToolUseResult)
				st.dirty = true
			}
		case "text":
			t := cleanUserText(b.Text)
			if isInterrupt(t) {
				interrupted = true
			} else if t != "" {
				texts = append(texts, t)
			}
		}
	}
	var out []proto.Block
	if len(texts) > 0 {
		out = append(out, proto.Block{Kind: "text", Text: strings.Join(texts, "\n")})
	}
	for i := range userImgs {
		out = append(out, proto.Block{Kind: "image", Image: &userImgs[i]})
	}
	if len(out) > 0 && !st.queuedEcho(texts, len(userImgs)) {
		st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: out}, e.UUID)
	}
	if interrupted {
		st.notice(e, e.UUID+"#interrupt", "Interrupted", "faint", "")
	}
}

var (
	bashInRe  = regexp.MustCompile(`(?s)<bash-input>(.*?)</bash-input>`)
	bashOutRe = regexp.MustCompile(`(?s)<bash-(?:stdout|stderr)>(.*?)</bash-(?:stdout|stderr)>`)
)

// userString handles content that is one string: typed text, a slash
// command, or the `!` shell mode's command and output.
func (st *transcriptState) userString(e rawEntry, s string) {
	if m := bashInRe.FindStringSubmatch(s); m != nil {
		st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "shell", Text: strings.TrimSpace(m[1])}}}, e.UUID)
		return
	}
	if outs := bashOutRe.FindAllStringSubmatch(s, -1); outs != nil {
		var parts []string
		for _, o := range outs {
			if t := strings.TrimRight(o[1], "\r\n "); t != "" {
				parts = append(parts, t)
			}
		}
		st.shellOutput(e, truncate(strings.Join(parts, "\n"), maxOutput))
		return
	}
	// A background task (a command run in the background, a subagent)
	// reporting back starts a turn with this record; it isn't the user's.
	if strings.HasPrefix(strings.TrimSpace(s), "<task-notification>") {
		summary := "A background task finished"
		if m := taskSummaryRe.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
			summary = strings.TrimSpace(m[1])
		}
		st.notice(e, e.UUID, summary, "faint", "")
		return
	}
	t := cleanUserText(s)
	switch {
	case isInterrupt(t):
		st.notice(e, e.UUID, "Interrupted", "faint", "")
	case t != "" && !st.queuedEcho([]string{t}, 0):
		st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "text", Text: t}}}, e.UUID)
	}
}

// shellOutput joins a `!` command's output to the command it belongs to.
func (st *transcriptState) shellOutput(e rawEntry, out string) {
	if n := len(st.msgs); n > 0 {
		m := st.msgs[n-1]
		if k := len(m.Blocks); m.Role == "user" && k > 0 && m.Blocks[k-1].Kind == "shell" && m.Blocks[k-1].Detail == "" {
			m.Blocks[k-1].Detail = out
			st.chain.own(m.ID, e.UUID)
			st.dirty = true
			return
		}
	}
	if out != "" {
		st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "shell", Detail: out}}}, e.UUID)
	}
}

func isInterrupt(s string) bool {
	return strings.HasPrefix(s, "[Request interrupted by user")
}

func (st *transcriptState) notice(e rawEntry, id, text, level, detail string) *proto.Message {
	m := &proto.Message{ID: id, Role: "system", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "notice", Text: text, Level: level, Detail: detail}}}
	st.add(m, e.UUID)
	return m
}

// compactSummary: the summary claude continues from after /compact is
// written as a user message; it shows as the compaction notice's body.
func (st *transcriptState) compactSummary(e rawEntry, summary string) {
	summary = truncate(strings.TrimSpace(summary), maxNotice)
	if c := st.compact; c != nil && c.Blocks[0].Detail == "" {
		c.Blocks[0].Detail = summary
		st.chain.own(c.ID, e.UUID)
		st.dirty = true
		return
	}
	st.compact = st.notice(e, e.UUID, "Conversation compacted", "info", summary)
}

// applyAttachment: a prompt typed while claude works is queued and written
// as an attachment, not as a user message.
func (st *transcriptState) applyAttachment(e rawEntry) {
	var a struct {
		Type        string          `json:"type"`
		CommandMode string          `json:"commandMode"`
		Prompt      json.RawMessage `json:"prompt"`
		Origin      struct {
			Kind string `json:"kind"`
		} `json:"origin"`
	}
	if !decodeTolerant(e.Attachment, &a) || a.Type != "queued_command" || a.CommandMode != "prompt" {
		return
	}
	// A subagent's hand-back is queued the same way; it is not the user's.
	if a.Origin.Kind != "" && a.Origin.Kind != "human" {
		return
	}
	var s string
	if json.Unmarshal(a.Prompt, &s) == nil {
		if t := cleanUserText(s); t != "" {
			st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "text", Text: t}}}, e.UUID)
			st.rememberQueued(t)
		}
		return
	}
	if _, ok := decodeBlocks(a.Prompt); ok {
		before := len(st.msgs)
		st.userContent(e, a.Prompt)
		if len(st.msgs) > before {
			st.rememberQueued(userText(a.Prompt))
		}
	}
}

func (st *transcriptState) applySystem(e rawEntry) {
	switch e.Subtype {
	case "compact_boundary":
		st.compact = st.notice(e, e.UUID, "Conversation compacted", "info", "")
	case "turn_duration":
		if m := st.lastAssistant(); m != nil && e.DurationMs > 0 {
			stats := proto.MessageStats{}
			if m.Stats != nil {
				stats = *m.Stats
			}
			stats.DurationMs = e.DurationMs
			m.Stats = &stats
			st.dirty = true
		}
	}
}

func (st *transcriptState) lastAssistant() *proto.Message {
	for i := len(st.msgs) - 1; i >= 0; i-- {
		switch st.msgs[i].Role {
		case "assistant":
			return st.msgs[i]
		case "user":
			return nil // this turn has no reply
		}
	}
	return nil
}

func (st *transcriptState) applyAssistant(e rawEntry) {
	blocks, ok := decodeBlocks(e.Message.Content)
	if !ok {
		return
	}
	id := e.Message.ID
	if id == "" {
		id = e.UUID
	}
	m := st.byID[id]
	if m == nil {
		m = &proto.Message{ID: id, Role: "assistant", Time: e.Timestamp}
		st.add(m, e.UUID)
	} else {
		st.chain.own(id, e.UUID)
	}
	for _, b := range blocks {
		switch b.Type {
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				m.Blocks = append(m.Blocks, proto.Block{Kind: "text", Text: b.Text})
			}
		case "thinking", "redacted_thinking":
			if strings.TrimSpace(b.Thinking) != "" {
				m.Blocks = append(m.Blocks, proto.Block{Kind: "thinking", Text: b.Thinking})
			} else if n := len(m.Blocks); n == 0 || m.Blocks[n-1].Kind != "notice" {
				// Thinking claude keeps to itself (redacted, or not
				// written out): a marker, so the turn doesn't look idle.
				m.Blocks = append(m.Blocks, proto.Block{Kind: "notice", Text: "Thought", Level: "faint"})
			}
		case "tool_use":
			t := toolBlock(b.ID, b.Name, b.Input)
			st.tools[b.ID] = t
			m.Blocks = append(m.Blocks, proto.Block{Kind: "tool", Tool: t})
		}
	}
	if out := e.Message.Usage.OutputTokens; out > 0 && (m.Stats == nil || out > m.Stats.OutputTokens) {
		stats := proto.MessageStats{}
		if m.Stats != nil {
			stats = *m.Stats
		}
		stats.OutputTokens = out // each record repeats the response's usage so far
		m.Stats = &stats
	}
	st.dirty = true
}

// queuedEcho: should the CLI also write a queued prompt as an ordinary user
// message once it is taken, that copy is not shown twice.
func (st *transcriptState) queuedEcho(texts []string, images int) bool {
	if len(st.queued) == 0 || images > 0 {
		return false
	}
	key := strings.Join(texts, "\n")
	for i, q := range st.queued {
		if q == key {
			st.queued = append(st.queued[:i], st.queued[i+1:]...)
			return true
		}
	}
	return false
}

func (st *transcriptState) rememberQueued(text string) {
	if text == "" {
		return
	}
	st.queued = append(st.queued, text)
	if len(st.queued) > 8 {
		st.queued = st.queued[1:]
	}
}

var (
	reminderRe = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>`)
	cmdNameRe  = regexp.MustCompile(`(?s)<command-name>(.*?)</command-name>`)
	// taskSummaryRe reads a <task-notification>'s one-line summary.
	taskSummaryRe = regexp.MustCompile(`(?s)<summary>(.*?)</summary>`)
	cmdArgsRe     = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)
)

// userText extracts the human-typed text from a user message content (string
// or blocks). Slash commands are shown as "/cmd args"; local command output
// and injected reminders are dropped.
func userText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return cleanUserText(s)
	}
	blocks, ok := decodeBlocks(raw)
	if !ok {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			if t := cleanUserText(b.Text); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func cleanUserText(s string) string {
	if strings.Contains(s, "<local-command-stdout>") || strings.Contains(s, "<local-command-caveat>") {
		return ""
	}
	if m := cmdNameRe.FindStringSubmatch(s); m != nil {
		out := strings.TrimSpace(m[1])
		if a := cmdArgsRe.FindStringSubmatch(s); a != nil && strings.TrimSpace(a[1]) != "" {
			out += " " + strings.TrimSpace(a[1])
		}
		return out
	}
	return strings.TrimSpace(reminderRe.ReplaceAllString(s, ""))
}

// contentText is a tool result's text; its images are shown as images.
func contentText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	blocks, ok := decodeBlocks(raw)
	if !ok {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}
