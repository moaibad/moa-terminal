// Package agy integrates the Antigravity CLI (`agy`). Its own history lives
// in an internal SQLite store, so moa reads it through ACP (`agy acp`), the
// documented protocol, instead of touching the database.
package agy

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"moa/core/acp"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

type Provider struct {
	deps providers.Deps
	acp  *acp.Client

	mu     sync.Mutex
	loaded map[string]loadedTranscript // by moa session id

	freshMu sync.Mutex
	freshAt time.Time
	fresh   []acp.SessionInfo // one-shot session/list, for titles

	models providers.ModelCache
}

type loadedTranscript struct {
	agentID string
	msgs    []proto.Message
}

func New(d providers.Deps) *Provider {
	p := &Provider{deps: d, loaded: map[string]loadedTranscript{}}
	p.acp = acp.New(p.startACP, d.Log, 2*time.Minute)
	return p
}

func (p *Provider) ID() string { return "agy" }

func (p *Provider) startACP(ctx context.Context) (*exec.Cmd, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return nil, err
	}
	home, _ := os.UserHomeDir()
	return launcher.Exec(ctx, bin, []string{"acp"}, p.deps.Env(), home), nil
}

func (p *Provider) Launch(ctx context.Context, req providers.LaunchRequest) (providers.LaunchSpec, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return providers.LaunchSpec{}, err
	}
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
	}
	if req.Profile.SkipPermissions {
		args = append(args, "--dangerously-skip-permissions")
	}
	if f := filepath.Join(p.deps.Paths.ProviderConfig("agy"), "settings.json"); fileExists(f) {
		args = append(args, "--settings", f)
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

// Forget drops cached transcript state when a session ends.
func (p *Provider) Forget(moaID string) {
	p.mu.Lock()
	delete(p.loaded, moaID)
	p.mu.Unlock()
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
