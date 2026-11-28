package rpc

import (
	"encoding/json"
	"sync"
)

// Conn is one control connection. Sending never blocks the caller: events go
// into a bounded queue and a slow client is dropped instead of stalling the
// daemon (a stuck UI must not freeze PTY reads).
type Conn struct {
	out       chan Envelope
	closeOnce sync.Once
	closed    chan struct{}

	mu         sync.Mutex
	closeHooks []func()
	hooksRan   bool
	values     map[string]any
}

const connQueue = 1024

func NewConn() *Conn {
	return &Conn{out: make(chan Envelope, connQueue), closed: make(chan struct{}), values: map[string]any{}}
}

// Outbox is drained by the transport writer.
func (c *Conn) Outbox() <-chan Envelope { return c.out }
func (c *Conn) Done() <-chan struct{}   { return c.closed }

func (c *Conn) Send(env Envelope) {
	select {
	case <-c.closed:
	case c.out <- env:
	default:
		c.Close()
	}
}

// Event is a convenience for sending one event to just this connection.
func (c *Conn) Event(typ string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	c.Send(Envelope{Type: typ, Data: b})
}

func (c *Conn) Close() { c.closeOnce.Do(func() { close(c.closed) }) }

// OnClose registers cleanup (e.g. drop a transcript subscription). A handler
// may still be running when the connection goes away; its hook then runs
// right here instead of never.
func (c *Conn) OnClose(f func()) {
	c.mu.Lock()
	if c.hooksRan {
		c.mu.Unlock()
		f()
		return
	}
	c.closeHooks = append(c.closeHooks, f)
	c.mu.Unlock()
}

func (c *Conn) runCloseHooks() {
	c.mu.Lock()
	hooks := c.closeHooks
	c.closeHooks = nil
	c.hooksRan = true
	c.mu.Unlock()
	for _, f := range hooks {
		f()
	}
}

// Value/SetValue let modules keep small per-connection state.
func (c *Conn) Value(key string) any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[key]
}

func (c *Conn) SetValue(key string, v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = v
}
