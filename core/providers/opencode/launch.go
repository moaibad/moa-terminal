// Package opencode integrates the opencode CLI. The TUI is started with
// --port so it serves its own HTTP API; moa reads messages, permissions and
// questions from there (spike S2) while the user still drives the TUI.
package opencode

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"moa/core/providers"
	"moa/proto"
)

type Provider struct {
	deps   providers.Deps
	http   *http.Client
	models providers.ModelCache
}

func New(d providers.Deps) *Provider {
	return &Provider{deps: d, http: &http.Client{Timeout: 5 * time.Second}}
}

func (p *Provider) ID() string { return "opencode" }

// allowAll is merged into the user's own opencode config (spike S5), so the
// 9router provider/model settings stay intact.
const allowAll = `{"permission":"allow"}`

func (p *Provider) Launch(ctx context.Context, req providers.LaunchRequest) (providers.LaunchSpec, error) {
	bin, err := p.deps.Resolve("opencode")
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	port, err := freePort()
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
		args = append(args, "--session", req.ResumeID)
	}
	args = append(args, "--port", strconv.Itoa(port), "--hostname", "127.0.0.1")
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	// The TUI has no effort flag (--variant exists only for `opencode run`).
	args = append(args, req.Profile.Args...)

	env := req.Env.Clone()
	if req.Profile.SkipPermissions && env.Get("OPENCODE_CONFIG_CONTENT") == "" {
		env.Set("OPENCODE_CONFIG_CONTENT", allowAll)
	}
	if f := filepath.Join(p.deps.Paths.ProviderConfig("opencode"), "opencode.json"); fileExists(f) {
		env.Set("OPENCODE_CONFIG", f)
	}
	for k, v := range req.Profile.Env {
		env.Set(k, v)
	}
	return providers.LaunchSpec{Binary: bin, Args: args, Env: env, AgentSessionID: agentID, Meta: map[string]string{"port": strconv.Itoa(port)}}, nil
}

func (p *Provider) EncodeText(text string) []byte { return providers.BracketedPaste(text) }
func (p *Provider) InterruptKeys() []byte         { return []byte{0x1b} }

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
