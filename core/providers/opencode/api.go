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
		return "", fmt.Errorf("opencode port not known yet")
	}
	return "http://127.0.0.1:" + port, nil
}

func (p *Provider) get(ctx context.Context, ref providers.SessionRef, path string, out any) error {
	return p.getWith(ctx, p.http, ref, path, out)
}

func (p *Provider) getWith(ctx context.Context, client *http.Client, ref providers.SessionRef, path string, out any) error {
	base, err := baseURL(ref)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("opencode %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// messages loads a session's whole conversation, one message at a time: a
// message of a shape moa doesn't know is skipped alone, and a field of an
// unexpected type costs only that field.
func (p *Provider) messages(ctx context.Context, ref providers.SessionRef, sessionID string) ([]apiMessage, error) {
	var raw []json.RawMessage
	if err := p.getWith(ctx, p.httpLong, ref, "/session/"+sessionID+"/message", &raw); err != nil {
		return nil, err
	}
	return decodeMessages(raw), nil
}

func decodeMessages(raw []json.RawMessage) []apiMessage {
	out := make([]apiMessage, 0, len(raw))
	for _, r := range raw {
		var m apiMessage
		if err := json.Unmarshal(r, &m); err != nil {
			if _, typeErr := err.(*json.UnmarshalTypeError); !typeErr {
				continue
			}
		}
		if m.Info.Role == "" {
			continue // not a message as moa knows them
		}
		out = append(out, m)
	}
	return out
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
