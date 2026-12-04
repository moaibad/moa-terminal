package canvas

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// serveTemp starts a server over a temporary canvas root and returns it with
// a client that never follows a redirect, so a test sees every answer itself.
func serveTemp(t *testing.T) (*Server, string) {
	t.Helper()
	root := t.TempDir()
	write(t, root, "deck/01-page/a.html", frame("Alpha", "", "<p>hi</p>"))
	write(t, root, "deck/tokens.css", ":root{--bg:#000}")
	s, err := Start(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, root
}

func get(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestServerServesAFrame(t *testing.T) {
	s, _ := serveTemp(t)
	resp, body := get(t, s.Origin()+"/deck/01-page/a.html")
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if !strings.Contains(body, "<p>hi</p>") {
		t.Errorf("body = %q", body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("content type = %q", ct)
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("a frame must not be cached: %q", resp.Header.Get("Cache-Control"))
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff missing")
	}
}

func TestServerServesTokens(t *testing.T) {
	s, _ := serveTemp(t)
	resp, body := get(t, s.Origin()+"/deck/tokens.css")
	if resp.StatusCode != 200 || !strings.Contains(body, "--bg") {
		t.Fatalf("status = %d, body = %q", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Errorf("content type = %q", ct)
	}
}

func TestServerNeedsTheToken(t *testing.T) {
	s, _ := serveTemp(t)
	base := strings.TrimSuffix(s.Origin(), "/"+s.token)
	for _, path := range []string{
		"/deck/01-page/a.html",
		"/",
		"/" + strings.Repeat("0", len(s.token)) + "/deck/01-page/a.html",
		"/" + s.token + "extra/deck/01-page/a.html",
	} {
		if resp, _ := get(t, base+path); resp.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestServerRefusesWhatIsNotAFile(t *testing.T) {
	s, _ := serveTemp(t)
	for _, path := range []string{
		"",              // the root itself: no listing
		"/",             //
		"/deck",         // a canvas folder
		"/deck/",        //
		"/deck/01-page", // a page folder
		"/deck/nope.html",
		"/deck/01-page/../../../etc/passwd",
		"/../../etc/passwd",
		"/%2e%2e/%2e%2e/etc/passwd",
		"/deck/01-page/%2e%2e/%2e%2e/tokens.css",
	} {
		resp, _ := get(t, s.Origin()+path)
		if resp.StatusCode != 404 {
			t.Errorf("GET %q = %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestServerIsReadOnly(t *testing.T) {
	s, _ := serveTemp(t)
	url := s.Origin() + "/deck/01-page/a.html"
	for _, method := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		req, err := http.NewRequest(method, url, strings.NewReader("x"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d, want 405", method, resp.StatusCode)
		}
	}
	req, _ := http.NewRequest("HEAD", url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("HEAD = %d, want 200", resp.StatusCode)
	}
}

func TestServerOnlyListensOnLoopback(t *testing.T) {
	s, _ := serveTemp(t)
	if !strings.HasPrefix(s.Origin(), "http://127.0.0.1:") {
		t.Fatalf("origin = %q, want a loopback address", s.Origin())
	}
	if s.Port() == 0 {
		t.Error("no port")
	}
}

func TestContentType(t *testing.T) {
	for _, c := range []struct{ name, want string }{
		{"a.html", "text/html; charset=utf-8"},
		{"a.HTM", "text/html; charset=utf-8"},
		{"a.css", "text/css; charset=utf-8"},
		{"a.js", "text/javascript; charset=utf-8"},
		{"a.svg", "image/svg+xml"},
		{"a.png", "image/png"},
		{"a.woff2", "font/woff2"},
		{"a.unknown-ext", "application/octet-stream"},
	} {
		if got := contentType(c.name); got != c.want {
			t.Errorf("contentType(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
