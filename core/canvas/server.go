package canvas

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

// Server is the canvas root served over HTTP, read-only, on the loopback.
//
// Why a second port rather than file:// — the board is an iframe per frame
// inside moa's own window, and a custom-scheme page may not frame a file://
// one. Why not the daemon's port — a page served from it would share the
// daemon's origin, and the Browser pane is deliberately kept away from that.
// This server answers GET and HEAD for one folder of the user's own design
// files and nothing else: no listing, no write, no daemon in reach.
type Server struct {
	root  string
	token string
	ln    net.Listener
	srv   *http.Server
	log   *slog.Logger
}

// Start serves root on a random loopback port. The folder is made if it is
// not there yet, so a first run has somewhere to put a canvas.
//
// log may be nil. With --debug it is the only way to see whether the window
// asked for a frame at all, which is the difference between a board that is
// empty and one whose frames were refused.
func Start(root string, log *slog.Logger) (*Server, error) {
	if root == "" {
		return nil, errors.New("canvas: no canvas folder")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		ln.Close()
		return nil, err
	}
	s := &Server{root: root, token: hex.EncodeToString(b[:]), ln: ln, log: log}
	s.srv = &http.Server{
		Handler:           http.HandlerFunc(s.serve),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

// Origin is where the window loads frames from, token and all. Every URL the
// board builds starts with it.
func (s *Server) Origin() string {
	if s == nil || s.ln == nil {
		return ""
	}
	return fmt.Sprintf("http://127.0.0.1:%d/%s", s.Port(), s.token)
}

func (s *Server) Port() int {
	if s == nil || s.ln == nil {
		return 0
	}
	if a, ok := s.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

func (s *Server) Close() error {
	if s == nil || s.srv == nil {
		return nil
	}
	return s.srv.Close()
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "canvas serves GET and HEAD", http.StatusMethodNotAllowed)
		return
	}
	// The token is the first path segment. Without it the port answers
	// nothing at all, so another program on this machine cannot read the
	// user's designs by guessing the port.
	rest, ok := strings.CutPrefix(strings.TrimPrefix(r.URL.Path, "/"), s.token)
	if !ok || (rest != "" && !strings.HasPrefix(rest, "/")) {
		http.NotFound(w, r)
		return
	}
	rel, err := Rel(rest)
	if err != nil || rel == "" {
		// No listing, and no index: a board asks for the files it knows.
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	if s.log != nil {
		s.log.Debug("canvas serve", "path", rel, "size", st.Size())
	}
	w.Header().Set("Content-Type", contentType(rel))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A frame is edited while it shows: the board reloads it, and a cached
	// copy would hide the edit it reloaded for.
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}

// contentType names the few types a canvas holds. mime answers most of them,
// but its table comes partly from the machine's own registry, which on
// Windows has been known to call .js something no browser will run.
func contentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".ttf":
		return "font/ttf"
	case ".otf":
		return "font/otf"
	case ".txt", ".md":
		return "text/plain; charset=utf-8"
	}
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return "application/octet-stream"
}
