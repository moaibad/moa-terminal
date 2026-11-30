// Package claude integrates Claude Code (`claude` CLI).
package claude

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"moa/core/providers"
	"moa/proto"
)

type Provider struct {
	deps providers.Deps

	mu          sync.Mutex
	transcripts map[string]*transcriptState // by moa session id
	history     map[string]historyEntry     // by file path
	pending     map[string][]proto.Prompt   // AskUserQuestion from hooks, by moa session id
}

func New(d providers.Deps) *Provider {
	return &Provider{deps: d, transcripts: map[string]*transcriptState{}, history: map[string]historyEntry{}, pending: map[string][]proto.Prompt{}}
}

func (p *Provider) ID() string { return "claude" }

func (p *Provider) Launch(ctx context.Context, req providers.LaunchRequest) (providers.LaunchSpec, error) {
	bin, err := p.deps.Resolve("claude")
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	// Attachments folder: readable without a permission prompt.
	// No --add-dir: claude asks to trust an added folder in every session
	// (a dialog moa must not answer). Reading attachments is allowed by a
	// Read rule in the session's settings instead (writeSettings).
	var args []string
	agentID := ""
	switch req.Mode {
	case proto.ModeContinue:
		args = append(args, "--continue")
	case proto.ModeResume:
		if req.ResumeID == "" {
			return providers.LaunchSpec{}, fmt.Errorf("resume needs a session id")
		}
		agentID = req.ResumeID
		args = append(args, "--resume", req.ResumeID)
	default:
		// Choosing the id ourselves means the chat view knows which
		// transcript file to read before claude even starts.
		agentID = newUUID()
		args = append(args, "--session-id", agentID)
	}
	perm, err := permissionArgs(req)
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	args = append(args, perm...)

	cfgDir := p.deps.Paths.ProviderConfig("claude")
	settings, err := writeSettings(filepath.Join(cfgDir, "settings.json"), req.StateDir, p.deps.DaemonExe, req.AddDirs)
	if err != nil {
		return providers.LaunchSpec{}, fmt.Errorf("claude settings: %w", err)
	}
	args = append(args, "--settings", settings)
	if f := filepath.Join(cfgDir, "mcp.json"); fileExists(f) {
		args = append(args, "--mcp-config", f)
	}
	prompt, err := appendPrompt(req.StateDir, cfgDir, req.Instructions)
	if err != nil {
		return providers.LaunchSpec{}, fmt.Errorf("claude system prompt: %w", err)
	}
	if prompt != "" {
		args = append(args, "--append-system-prompt-file", prompt)
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if req.Effort != "" {
		args = append(args, "--effort", req.Effort)
	}
	args = append(args, req.Profile.Args...)

	env := req.Env.Clone()
	for k, v := range req.Profile.Env {
		env.Set(k, v)
	}
	return providers.LaunchSpec{Binary: bin, Args: args, Env: env, AgentSessionID: agentID}, nil
}

func (p *Provider) EncodeText(text string) []byte { return providers.BracketedPaste(text) }
func (p *Provider) InterruptKeys() []byte         { return []byte{0x1b} }

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
