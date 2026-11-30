package discord

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Discord's local RPC: every message is a frame of an 8-byte header (opcode,
// payload length, both little-endian uint32) and a JSON payload.
const (
	opHandshake = 0
	opFrame     = 1
	opClose     = 2
	opPing      = 3
	opPong      = 4
)

// maxFrame bounds what a reply may claim to be: the client never needs more
// than a few KB, and a garbled length must not make it allocate gigabytes.
const maxFrame = 1 << 20

func writeFrame(w io.Writer, op uint32, payload []byte) error {
	buf := make([]byte, 8+len(payload))
	binary.LittleEndian.PutUint32(buf[0:4], op)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	_, err := w.Write(buf)
	return err
}

func readFrame(r io.Reader) (op uint32, payload []byte, err error) {
	var head [8]byte
	if _, err = io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	op = binary.LittleEndian.Uint32(head[0:4])
	n := binary.LittleEndian.Uint32(head[4:8])
	if n > maxFrame {
		return 0, nil, fmt.Errorf("discord: frame of %d bytes", n)
	}
	payload = make([]byte, n)
	if _, err = io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	return op, payload, nil
}

// message is the part of Discord's replies the client reads; anything else
// in them is ignored.
type message struct {
	Cmd   string `json:"cmd"`
	Evt   string `json:"evt"`
	Nonce string `json:"nonce"`
	Data  struct {
		User struct {
			Username   string `json:"username"`
			GlobalName string `json:"global_name"`
		} `json:"user"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"data"`
	// A close frame carries its reason at the top level.
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// client is one connection to the Discord app.
type client struct {
	conn io.ReadWriteCloser
	User string // the Discord account's display name, from READY

	wmu   sync.Mutex
	nonce atomic.Uint64
	done  chan struct{}

	mu      sync.Mutex
	lastErr string // the last error Discord answered a command with
}

// handshakeTimeout: an app that accepts the connection but never answers
// (Discord still starting, a stale socket) must not hang the loop.
const handshakeTimeout = 10 * time.Second

// connect says hello on an open connection and waits for READY.
func connect(conn io.ReadWriteCloser, clientID string) (*client, error) {
	c := &client{conn: conn, done: make(chan struct{})}
	hello, _ := json.Marshal(map[string]any{"v": 1, "client_id": clientID})
	if err := c.write(opHandshake, hello); err != nil {
		conn.Close()
		return nil, err
	}
	type result struct {
		m   message
		op  uint32
		err error
	}
	got := make(chan result, 1)
	go func() {
		op, p, err := readFrame(conn)
		var m message
		if err == nil {
			err = json.Unmarshal(p, &m)
		}
		got <- result{m, op, err}
	}()
	select {
	case r := <-got:
		if r.err != nil {
			conn.Close()
			return nil, r.err
		}
		if r.op == opClose {
			conn.Close()
			return nil, fmt.Errorf("discord refused the connection: %s", r.m.Message)
		}
		if r.m.Evt != "READY" {
			conn.Close()
			return nil, fmt.Errorf("discord: unexpected %q before READY", r.m.Evt)
		}
		c.User = r.m.Data.User.GlobalName
		if c.User == "" {
			c.User = r.m.Data.User.Username
		}
	case <-time.After(handshakeTimeout):
		conn.Close()
		return nil, errors.New("discord did not answer the handshake")
	}
	go c.readLoop()
	return c, nil
}

func (c *client) write(op uint32, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return writeFrame(c.conn, op, payload)
}

// readLoop drains replies (an unread pipe fills up and blocks Discord),
// answers pings and closes the client when Discord goes away.
func (c *client) readLoop() {
	defer close(c.done)
	defer c.conn.Close()
	for {
		op, p, err := readFrame(c.conn)
		if err != nil {
			return
		}
		switch op {
		case opPing:
			if c.write(opPong, p) != nil {
				return
			}
		case opClose:
			return
		case opFrame:
			var m message
			if json.Unmarshal(p, &m) == nil && m.Evt == "ERROR" {
				c.mu.Lock()
				c.lastErr = m.Data.Message
				c.mu.Unlock()
			}
		}
	}
}

// Done is closed once the connection is gone.
func (c *client) Done() <-chan struct{} { return c.done }

// Err is the last error Discord answered with, "" if none.
func (c *client) Err() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastErr
}

// SetActivity shows a (nil clears it). pid ties it to a process: Discord
// drops the presence by itself when that process exits.
func (c *client) SetActivity(pid int, a *Activity) error {
	c.mu.Lock()
	c.lastErr = ""
	c.mu.Unlock()
	body, err := json.Marshal(map[string]any{
		"cmd":   "SET_ACTIVITY",
		"nonce": strconv.FormatUint(c.nonce.Add(1), 10),
		"args":  map[string]any{"pid": pid, "activity": a},
	})
	if err != nil {
		return err
	}
	return c.write(opFrame, body)
}

func (c *client) Close() {
	_ = c.write(opClose, []byte("{}"))
	c.conn.Close()
	<-c.done
}
