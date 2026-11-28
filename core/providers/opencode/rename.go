package opencode

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"moa/core/launcher"
	"moa/core/providers"
)

// RenameHistory sets the session title through opencode's own API: the open
// tab's TUI server when there is one, otherwise a short-lived `opencode serve`.
func (p *Provider) RenameHistory(ctx context.Context, projectDir, id, title string, open *providers.OpenSession) error {
	title = providers.CleanTitle(title)
	if title == "" {
		return fmt.Errorf("title is empty")
	}
	if !sessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid session id")
	}
	if open != nil && open.Ref.Meta["port"] != "" {
		return p.patchTitle(ctx, "http://127.0.0.1:"+open.Ref.Meta["port"], id, title)
	}

	bin, err := p.deps.Resolve("opencode")
	if err != nil {
		return err
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	dir := projectDir
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		dir, _ = os.UserHomeDir()
	}
	srv := launcher.Exec(context.Background(), bin, []string{"serve", "--port", strconv.Itoa(port), "--hostname", "127.0.0.1"}, p.deps.Env(), dir)
	// In a kill-on-close job: `opencode serve` starts the user's MCP servers.
	if err := launcher.Start(srv); err != nil {
		return fmt.Errorf("start opencode serve: %w", err)
	}
	defer func() { _ = launcher.KillTree(srv); _ = srv.Wait() }()

	base := "http://127.0.0.1:" + strconv.Itoa(port)
	deadline := time.Now().Add(20 * time.Second)
	for {
		if resp, err := p.http.Get(base + "/session"); err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return fmt.Errorf("opencode serve did not start")
		}
		time.Sleep(300 * time.Millisecond)
	}
	return p.patchTitle(ctx, base, id, title)
}

func (p *Provider) patchTitle(ctx context.Context, base, id, title string) error {
	b, _ := json.Marshal(map[string]string{"title": title})
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, base+"/session/"+id, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("opencode rename: %s", resp.Status)
	}
	return nil
}
