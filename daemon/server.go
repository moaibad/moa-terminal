// Package daemon is the transport: it serves the control WebSocket, the PTY
// stream WebSocket and the ingest endpoint for agent hooks. It knows nothing
// about features; modules plug in through daemon/rpc.
package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"moa/daemon/rpc"
	"moa/proto"
)

// StreamTarget is a session as the PTY stream endpoint sees it.
type StreamTarget interface {
	Subscribe() (replay []byte, ch <-chan []byte, cancel func())
	Write(b []byte) error
	Resize(cols, rows int)
}

type Options struct {
	Router     *rpc.Router
	Log        *slog.Logger
	DaemonFile string
	Version    string
	Dev        bool
	IdleAfter  time.Duration
	Streams    func(id string) (StreamTarget, bool)
	Busy       func() bool // true while sessions are running
	OnShutdown func()
}

type Server struct {
	o      Options
	token  string
	conns  atomic.Int64
	active atomic.Int64 // unix nanos of last activity
	stop   chan struct{}
	once   sync.Once
}

func New(o Options) *Server {
	s := &Server{o: o, token: newToken(), stop: make(chan struct{})}
	s.active.Store(time.Now().UnixNano())
	o.Router.OnConnCount(func(n int) {
		s.conns.Store(int64(n))
		s.active.Store(time.Now().UnixNano())
	})
	return s
}

// Shutdown stops the server (also triggered by idle timeout).
func (s *Server) Shutdown() { s.once.Do(func() { close(s.stop) }) }

// Run listens on a random loopback port, publishes daemon.json and serves
// until shutdown.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	info := proto.DaemonInfo{PID: pid(), Port: port, Token: s.token, ProtocolVersion: proto.ProtocolVersion,
		StartedAt: time.Now().UTC().Format(time.RFC3339), Version: s.o.Version}
	if err := writeDiscovery(s.o.DaemonFile, info); err != nil {
		ln.Close()
		return err
	}
	defer removeDiscovery(s.o.DaemonFile, info.PID)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.auth(s.handleHealth))
	mux.HandleFunc("GET /ws/control", s.auth(s.handleControl))
	mux.HandleFunc("GET /ws/session/{id}", s.auth(s.handleStream))
	mux.HandleFunc("POST /ingest", s.auth(s.handleIngest))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	go s.idleWatch()
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	s.o.Log.Info("daemon listening", "port", port, "dev", s.o.Dev)

	select {
	case <-ctx.Done():
	case <-s.stop:
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			s.o.Log.Error("serve", "err", err)
		}
	}
	if s.o.OnShutdown != nil {
		s.o.OnShutdown()
	}
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
	return nil
}

func (s *Server) touch() { s.active.Store(time.Now().UnixNano()) }

// idleWatch exits the daemon when no window is connected and no session is
// running for IdleAfter — nothing would ever reconnect to it otherwise.
func (s *Server) idleWatch() {
	if s.o.IdleAfter <= 0 {
		return
	}
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
		busy := s.o.Busy != nil && s.o.Busy()
		if s.conns.Load() > 0 || busy {
			s.touch()
			continue
		}
		if time.Since(time.Unix(0, s.active.Load())) >= s.o.IdleAfter {
			s.o.Log.Info("idle shutdown")
			s.Shutdown()
			return
		}
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": s.o.Version, "protocolVersion": proto.ProtocolVersion, "dev": s.o.Dev})
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	id := r.URL.Query().Get("session")
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil || kind == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	s.touch()
	s.o.Router.Ingest(kind, id, body)
	w.WriteHeader(http.StatusNoContent)
}

// macWindowOrigin is what moa's own window sends on macOS: WKWebView serves
// the app from wails://localhost, where WebView2 on Windows uses
// wails.localhost. It cannot go in OriginPatterns, which compares hosts and
// ignores the scheme — "localhost" there would also admit any http://localhost
// page the user happens to be serving. So this one origin is matched whole.
const macWindowOrigin = "wails://localhost"

func (s *Server) accept(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	opts := &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled}
	if r.Header.Get("Origin") == macWindowOrigin {
		opts.InsecureSkipVerify = true // the exact match above is the check
	} else {
		opts.OriginPatterns = []string{"wails.localhost", "wails.localhost:*"}
		if s.o.Dev {
			opts.OriginPatterns = append(opts.OriginPatterns, "localhost:*", "127.0.0.1:*")
		}
	}
	c, err := websocket.Accept(w, r, opts)
	if err != nil {
		s.o.Log.Warn("ws accept", "origin", r.Header.Get("Origin"), "err", err)
		return nil, err
	}
	// Room for a 20 MB attachment base64-encoded (4/3) plus the envelope.
	c.SetReadLimit(32 << 20)
	return c, nil
}

func (s *Server) handleControl(w http.ResponseWriter, r *http.Request) {
	ws, err := s.accept(w, r)
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	conn := rpc.NewConn()
	s.o.Router.Attach(conn)
	defer s.o.Router.Detach(conn)
	defer conn.Close()

	go func() { // writer
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case <-conn.Done():
				return
			case env := <-conn.Outbox():
				b, _ := json.Marshal(env)
				wctx, wcancel := context.WithTimeout(ctx, 30*time.Second)
				err := ws.Write(wctx, websocket.MessageText, b)
				wcancel()
				if err != nil {
					return
				}
			}
		}
	}()
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			ws.Close(websocket.StatusNormalClosure, "")
			return
		}
		s.touch()
		var req rpc.Envelope
		if json.Unmarshal(data, &req) != nil {
			continue
		}
		if reply, ok := s.builtin(req); ok {
			conn.Send(reply)
			continue
		}
		go conn.Send(s.o.Router.Dispatch(ctx, conn, req))
	}
}

// builtin answers the messages about the daemon itself, which no module
// owns: the handshake and a stop the window asks for.
func (s *Server) builtin(req rpc.Envelope) (rpc.Envelope, bool) {
	switch req.Type {
	case "hello":
		return s.hello(req), true
	case "daemon.shutdown":
		// The same path as idle shutdown: OnShutdown ends every session
		// before the process exits, so no agent is left orphaned. The reply
		// may not make it out before the socket closes; the window treats
		// the dropped connection as the answer.
		s.o.Log.Info("shutdown requested by the window")
		s.Shutdown()
		return rpc.Envelope{ID: req.ID, Type: req.Type, Data: json.RawMessage(`{}`)}, true
	}
	return rpc.Envelope{}, false
}

func (s *Server) hello(req rpc.Envelope) rpc.Envelope {
	b, _ := json.Marshal(proto.HelloReply{ProtocolVersion: proto.ProtocolVersion, DaemonVersion: s.o.Version, Dev: s.o.Dev})
	return rpc.Envelope{ID: req.ID, Type: req.Type, Data: b}
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	target, ok := s.o.Streams(r.PathValue("id"))
	if !ok {
		http.Error(w, "unknown session", http.StatusNotFound)
		return
	}
	ws, err := s.accept(w, r)
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	replay, ch, unsub := target.Subscribe()
	defer unsub()

	go func() { // writer: replay, then live output
		defer cancel()
		if len(replay) > 0 {
			if ws.Write(ctx, websocket.MessageBinary, replay) != nil {
				return
			}
		}
		for {
			select {
			case <-ctx.Done():
				return
			case b, ok := <-ch:
				if !ok {
					ws.Close(websocket.StatusTryAgainLater, "slow consumer")
					return
				}
				if ws.Write(ctx, websocket.MessageBinary, b) != nil {
					return
				}
			}
		}
	}()
	for {
		typ, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		s.touch()
		if typ == websocket.MessageBinary {
			_ = target.Write(data)
			continue
		}
		var m proto.StreamResize
		if json.Unmarshal(data, &m) == nil && strings.EqualFold(m.Type, "resize") {
			target.Resize(m.Cols, m.Rows)
		}
	}
}
