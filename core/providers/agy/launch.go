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
	"strings"
	"sync"
	"time"

	"moa/core/acp"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

type Provider struct {
	deps providers.Deps

	// pluginOK: moa's plugin is in place (or the user removed it), checked
	// once per daemon run (plugin.go).
	pluginMu sync.Mutex
	pluginOK bool

	mu     sync.Mutex
	loaded map[string]loadedTranscript // by moa session id
	// existed is, per new tab (moa session id), the conversations that were
	// on disk before it launched: they can't be the one it starts.
	existed map[string]map[string]bool
	// renaming is the conversations a hidden `agy --resume` is renaming,
	// with their folder: a second TUI on one of them would race it.
	renaming map[string]string

	// One-shot session/list results, shared by titles, history and session
	// resolution; one listing runs at a time and the others wait for it.
	freshMu   sync.Mutex
	freshAt   time.Time
	fresh     []acp.SessionInfo
	freshGen  int           // bumped by dropTitleCache: older results are stale
	freshWait chan struct{} // closed when the running listing ends

	models providers.ModelCache
}

type loadedTranscript struct {
	agentID string
	msgs    []proto.Message
}

func New(d providers.Deps) *Provider {
	return &Provider{deps: d, loaded: map[string]loadedTranscript{}, existed: map[string]map[string]bool{}, renaming: map[string]string{}}
}

func (p *Provider) ID() string { return "agy" }

// noAutoUpdate turns off agy's own update check in every agy moa starts.
// The check runs agy again with a console of its own, which Windows hands to
// the default terminal: a terminal window flashed up at random, even with no
// tab open (traced 2026-11-29). agy only honours "true", not "1". The user
// updates agy by hand with `agy update`.
const noAutoUpdate = "AGY_CLI_DISABLE_AUTO_UPDATE"

// env is the clean environment for agy's background helpers.
func (p *Provider) env() launcher.Env {
	e := p.deps.Env()
	e.Set(noAutoUpdate, "true")
	return e
}

func (p *Provider) startACP(ctx context.Context) (*exec.Cmd, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return nil, err
	}
	home, _ := os.UserHomeDir()
	return launcher.Exec(ctx, bin, []string{"acp"}, p.env(), home), nil
}

func (p *Provider) Launch(ctx context.Context, req providers.LaunchRequest) (providers.LaunchSpec, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	if err := p.renameConflict(req.Mode, req.ResumeID, req.Project.Dir); err != nil {
		return providers.LaunchSpec{}, err
	}
	// No --add-dir for the attachments folder: agy records the
	// alphabetically first workspace as the conversation's folder, so a
	// session in D:\Code\x was listed under ~/.moa/state/attachments and moa
	// could neither find its conversation nor show it in the project's
	// history (seen end to end). agy reads an attached file by its path.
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
	// Every mode: a conversation that was on disk at launch is never one
	// this tab started, which also tells a /clear or /new later (a new
	// conversation) from the one it resumed.
	if ids := conversationsOnDisk(); ids != nil {
		p.mu.Lock()
		p.existed[req.MoaSessionID] = ids
		p.mu.Unlock()
	}
	perm, err := permissionArgs(req)
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	args = append(args, perm...)
	if f := filepath.Join(p.deps.Paths.ProviderConfig("agy"), "settings.json"); fileExists(f) {
		args = append(args, "--settings", f)
	}
	// req.Instructions (moa's agent kit) can't be passed: agy has no flag
	// for an extra system prompt. Its plugin points it at `moa_daemon
	// guide` instead (plugin.go), read as the tab starts.
	p.ensurePlugin(ctx)
	model, passEffort, err := p.launchModel(ctx, req.Model, req.Effort)
	if err != nil {
		p.Forget(req.MoaSessionID)
		return providers.LaunchSpec{}, err
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	if passEffort {
		args = append(args, "--effort", req.Effort)
	}
	args = append(args, req.Profile.Args...)
	env := req.Env.Clone()
	// Before the profile's own variables, so a profile can turn updates on.
	env.Set(noAutoUpdate, "true")
	// The plugin's rule names moa_daemon without a path; this is its path
	// for a tab whose PATH lacks ~/.moa/bin.
	if p.deps.DaemonExe != "" {
		env.Set("MOA_DAEMON", p.deps.DaemonExe)
	}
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
	p.loaded[moaID] = loadedTranscript{} // a tombstone, see LoadTranscript
	delete(p.existed, moaID)
	p.mu.Unlock()
}

// conversationsOnDisk lists the conversation ids agy has stored (one
// conversations/<id>.db each), or nil when the folder can't be read. A
// directory listing is instant, unlike starting `agy acp` to ask.
func conversationsOnDisk() map[string]bool {
	ents, err := os.ReadDir(filepath.Join(dataDir(), "conversations"))
	if err != nil {
		return nil
	}
	ids := map[string]bool{}
	for _, e := range ents {
		if id, ok := strings.CutSuffix(e.Name(), ".db"); ok && !e.IsDir() && conversationIDRe.MatchString(id) {
			ids[id] = true
		}
	}
	return ids
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
