package daemon

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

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
