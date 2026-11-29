// Package rpc is the small message router the daemon modules plug into.
// It knows nothing about features: modules register handlers by message type,
// and the transport (daemon/server.go) feeds it envelopes.
package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
)

// Envelope is the wire format on /ws/control.
// Requests carry an ID; replies echo it; events have no ID.
type Envelope struct {
	ID    string          `json:"id,omitempty"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// Handler answers one request. The returned value is JSON-encoded as the reply.
type Handler func(ctx context.Context, c *Conn, data json.RawMessage) (any, error)

// IngestHandler receives payloads POSTed by agent hooks/statusline.
type IngestHandler func(moaSessionID string, payload []byte)

// Module is one feature domain.
type Module interface {
	Name() string
	Register(r *Router)
}

// Router dispatches requests and fans out events to all connections.
type Router struct {
	log      *slog.Logger
	mu       sync.RWMutex
	handlers map[string]Handler
	ingest   map[string][]IngestHandler
	conns    map[*Conn]struct{}
	onConn   []func(count int)
}

func NewRouter(log *slog.Logger) *Router {
	return &Router{
		log:      log,
		handlers: map[string]Handler{},
		ingest:   map[string][]IngestHandler{},
		conns:    map[*Conn]struct{}{},
	}
}

func (r *Router) Log() *slog.Logger { return r.log }

// Handle registers a request handler. Registering a type twice is a bug.
func (r *Router) Handle(typ string, h Handler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.handlers[typ]; dup {
		panic("rpc: duplicate handler " + typ)
	}
	r.handlers[typ] = h
}

// OnIngest subscribes to hook ("hook") or statusline ("statusline") payloads.
func (r *Router) OnIngest(kind string, h IngestHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ingest[kind] = append(r.ingest[kind], h)
}

// OnConnCount is called whenever the number of control connections changes
// (used by idle shutdown).
func (r *Router) OnConnCount(f func(count int)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onConn = append(r.onConn, f)
}

// Ingest delivers an agent payload to every subscriber.
func (r *Router) Ingest(kind, moaSessionID string, payload []byte) {
	r.mu.RLock()
	hs := append([]IngestHandler(nil), r.ingest[kind]...)
	r.mu.RUnlock()
	for _, h := range hs {
		func() {
			defer func() {
				if p := recover(); p != nil {
					r.log.Error("ingest handler panic", "kind", kind, "panic", p)
				}
			}()
			h(moaSessionID, payload)
		}()
	}
}

// Dispatch runs a request and returns the reply envelope.
func (r *Router) Dispatch(ctx context.Context, c *Conn, req Envelope) Envelope {
	r.mu.RLock()
	h, ok := r.handlers[req.Type]
	r.mu.RUnlock()
	reply := Envelope{ID: req.ID, Type: req.Type}
	if !ok {
		reply.Error = "unknown message type: " + req.Type
		return reply
	}
	res, err := safeCall(ctx, h, c, req.Data)
	if err != nil {
		reply.Error = err.Error()
		return reply
	}
	if res != nil {
		b, err := json.Marshal(res)
		if err != nil {
			reply.Error = err.Error()
			return reply
		}
		reply.Data = b
	}
	return reply
}

func safeCall(ctx context.Context, h Handler, c *Conn, data json.RawMessage) (res any, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("internal error: %v", p)
		}
	}()
	return h(ctx, c, data)
}

// Broadcast sends an event to every connected client.
func (r *Router) Broadcast(typ string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		r.log.Error("broadcast marshal", "type", typ, "err", err)
		return
	}
	env := Envelope{Type: typ, Data: b}
	r.mu.RLock()
	conns := make([]*Conn, 0, len(r.conns))
	for c := range r.conns {
		conns = append(conns, c)
	}
	r.mu.RUnlock()
	for _, c := range conns {
		c.Send(env)
	}
}

// ConnCount is how many control connections are attached right now, so a
// module can tell at once that nobody is there to answer an event.
func (r *Router) ConnCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.conns)
}

// Attach registers a connection; Detach removes it and runs its close hooks.
func (r *Router) Attach(c *Conn) {
	r.mu.Lock()
	r.conns[c] = struct{}{}
	n := len(r.conns)
	cbs := append([]func(int){}, r.onConn...)
	r.mu.Unlock()
	for _, f := range cbs {
		f(n)
	}
}

func (r *Router) Detach(c *Conn) {
	r.mu.Lock()
	delete(r.conns, c)
	n := len(r.conns)
	cbs := append([]func(int){}, r.onConn...)
	r.mu.Unlock()
	c.runCloseHooks()
	for _, f := range cbs {
		f(n)
	}
}

// Decode is a helper for handlers.
func Decode[T any](data json.RawMessage) (T, error) {
	var v T
	if len(data) == 0 {
		return v, nil
	}
	err := json.Unmarshal(data, &v)
	return v, err
}
