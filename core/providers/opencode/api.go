package opencode

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"moa/core/providers"
)

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func baseURL(ref providers.SessionRef) (string, error) {
	port := ref.Meta["port"]
	if port == "" {
		return "", fmt.Errorf("port opencode belum diketahui")
	}
	return "http://127.0.0.1:" + port, nil
}

func (p *Provider) get(ctx context.Context, ref providers.SessionRef, path string, out any) error {
	base, err := baseURL(ref)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("opencode %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (p *Provider) post(ctx context.Context, ref providers.SessionRef, path string, body any) error {
	base, err := baseURL(ref)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(b))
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
		return fmt.Errorf("opencode %s: %s", path, resp.Status)
	}
	return nil
}

// sameDir compares Windows paths case-insensitively.
func sameDir(a, b string) bool {
	clean := func(s string) string {
		return strings.ToLower(strings.TrimRight(filepath.Clean(s), `\/`))
	}
	return a != "" && clean(a) == clean(b)
}
