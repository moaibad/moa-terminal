// Package opencode integrates the opencode CLI. The TUI is started with
// --port so it serves its own HTTP API; moa reads messages, permissions and
// questions from there (spike S2) while the user still drives the TUI.
package opencode

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"moa/core/providers"
	"moa/proto"
)

type Provider struct {
	deps providers.Deps
	http *http.Client
	// httpLong loads whole conversations (GET /session/{id}/message), which
	// take longer than 5 s on long ones.
	httpLong *http.Client
	models   providers.ModelCache
}

func New(d providers.Deps) *Provider {
	return &Provider{deps: d, http: &http.Client{Timeout: 5 * time.Second}, httpLong: &http.Client{Timeout: 60 * time.Second}}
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
	// A continued conversation keeps its own model just like a resumed one
	// (see ResumeKeepsModel), so --model would only be ignored there.
	if req.Model != "" && req.Mode != proto.ModeContinue {
		args = append(args, "--model", req.Model)
	}
	perm, allow, err := permissionArgs(req)
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	args = append(args, perm...)
	// The TUI has no effort flag (--variant exists only for `opencode run`).
	args = append(args, req.Profile.Args...)

	env := req.Env.Clone()
	if f := filepath.Join(p.deps.Paths.ProviderConfig("opencode"), "opencode.json"); fileExists(f) {
		env.Set("OPENCODE_CONFIG", f)
	}
	for k, v := range req.Profile.Env {
		env.Set(k, v)
	}
	if allow {
		merged, err := withAllowAll(env.Get("OPENCODE_CONFIG_CONTENT"))
		if err != nil {
			return providers.LaunchSpec{}, err
		}
		env.Set("OPENCODE_CONFIG_CONTENT", merged)
	}

	// moa's agent kit: what moa itself lets this tab's agent do.
	if f, err := providers.WriteInstructions(req.StateDir, req.Instructions); err != nil {
		return providers.LaunchSpec{}, fmt.Errorf("opencode instructions: %w", err)
	} else if f != "" {
		merged, err := withInstructions(env.Get("OPENCODE_CONFIG_CONTENT"), f)
		if err != nil {
			return providers.LaunchSpec{}, err
		}
		env.Set("OPENCODE_CONFIG_CONTENT", merged)
	}

	// Attachments folder: opencode asks before reading outside the project.
	if len(req.AddDirs) > 0 {
		merged, err := withExternalDirs(env.Get("OPENCODE_CONFIG_CONTENT"), req.AddDirs)
		if err != nil {
			return providers.LaunchSpec{}, err
		}
		env.Set("OPENCODE_CONFIG_CONTENT", merged)
	}
	return providers.LaunchSpec{Binary: bin, Args: args, Env: env, AgentSessionID: agentID, Meta: map[string]string{"port": strconv.Itoa(port)}}, nil
}

// withAllowAll adds "permission":"allow" to inline config the user (or the
// profile) already passes in OPENCODE_CONFIG_CONTENT, keeping the rest:
// replacing it would drop their settings, skipping it would silently ignore
// skipPermissions.
func withAllowAll(content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return allowAll, nil
	}
	cfg := map[string]any{}
	if err := json.Unmarshal([]byte(content), &cfg); err != nil || cfg == nil {
		return "", fmt.Errorf("OPENCODE_CONFIG_CONTENT is not a JSON object, so skipPermissions can't be added to it")
	}
	cfg["permission"] = "allow"
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(b), nil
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
