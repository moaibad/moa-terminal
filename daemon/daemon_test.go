package daemon

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"moa/daemon/rpc"
)

func TestAuthRequiresToken(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(Options{Router: rpc.NewRouter(log), Log: log})
	h := s.auth(s.handleHealth)

	for _, tc := range []struct {
		name  string
		setup func(r *http.Request)
		want  int
	}{
		{"none", func(r *http.Request) {}, http.StatusUnauthorized},
		{"wrong", func(r *http.Request) { r.Header.Set("X-Moa-Token", "nope") }, http.StatusUnauthorized},
		{"header", func(r *http.Request) { r.Header.Set("X-Moa-Token", s.token) }, http.StatusOK},
		{"query", func(r *http.Request) { q := r.URL.Query(); q.Set("token", s.token); r.URL.RawQuery = q.Encode() }, http.StatusOK},
	} {
		r := httptest.NewRequest(http.MethodGet, "/health", nil)
		tc.setup(r)
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, w.Code, tc.want)
		}
	}
}

func TestIngestReachesSubscribers(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := rpc.NewRouter(log)
	got := ""
	router.OnIngest("hook", func(id string, payload []byte) { got = id + ":" + string(payload) })
	s := New(Options{Router: router, Log: log})
	r := httptest.NewRequest(http.MethodPost, "/ingest?kind=hook&session=abc", stringsReader(`{"x":1}`))
	r.Header.Set("X-Moa-Token", s.token)
	w := httptest.NewRecorder()
	s.auth(s.handleIngest)(w, r)
	if w.Code != http.StatusNoContent || got != `abc:{"x":1}` {
		t.Fatalf("code %d got %q", w.Code, got)
	}
}

func TestShutdownMessageStopsTheServer(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(Options{Router: rpc.NewRouter(log), Log: log})
	reply, ok := s.builtin(rpc.Envelope{ID: "1", Type: "daemon.shutdown"})
	if !ok || reply.ID != "1" || reply.Error != "" {
		t.Fatalf("reply %+v ok %v", reply, ok)
	}
	select {
	case <-s.stop:
	default:
		t.Fatal("server not stopping")
	}
	if _, ok := s.builtin(rpc.Envelope{Type: "session.list"}); ok {
		t.Fatal("module messages must go to the router")
	}
}

type sr struct {
	s string
	i int
}

func (r *sr) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}

func stringsReader(s string) io.Reader { return &sr{s: s} }

// The window's own page must get through on both platforms, and nothing else:
// a page on http://localhost shares the host with macOS's wails://localhost,
// so only a whole-origin match can tell them apart.
func TestAcceptAllowsOnlyTheAppsOwnOrigin(t *testing.T) {
	for _, dev := range []bool{false, true} {
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		s := New(Options{Router: rpc.NewRouter(log), Log: log, Dev: dev})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := s.accept(w, r)
			if err != nil {
				return
			}
			c.Close(websocket.StatusNormalClosure, "")
		}))

		for _, tc := range []struct {
			origin string
			want   bool
		}{
			{"wails://localhost", true},       // macOS, WKWebView
			{"https://wails.localhost", true}, // Windows, WebView2
			{"http://wails.localhost", true},  // Windows, over http
			{"", true},                        // not a browser; the token still applies
			{"http://localhost:5173", dev},    // a dev server the user happens to run
			{"http://127.0.0.1:9245", dev},    // the browser-testing setup
			{"http://localhost", false},       // same host as macOS's origin, other scheme
			{"https://wails.localhost.evil", false},
			{"https://evil.example", false},
		} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			opts := &websocket.DialOptions{HTTPHeader: http.Header{}}
			if tc.origin != "" {
				opts.HTTPHeader.Set("Origin", tc.origin)
			}
			c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), opts)
			if err == nil {
				c.Close(websocket.StatusNormalClosure, "")
			}
			cancel()
			if got := err == nil; got != tc.want {
				t.Errorf("dev=%v origin %q: accepted=%v, want %v (%v)", dev, tc.origin, got, tc.want, err)
			}
		}
		srv.Close()
	}
}
