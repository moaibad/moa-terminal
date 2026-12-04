package canvas

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"moa/core/home"
	"moa/daemon/rpc"
	"moa/proto"
)

// DefaultTimeout bounds how long `canvas show` waits for the window. A board
// swap is instant; a window that never answers must not hang the agent.
const DefaultTimeout = 20 * time.Second

// ErrNoWindow is what the agent reads when nothing can show a board.
var ErrNoWindow = errors.New("moa's window didn't answer: the canvas board lives there, so open moa's window")

// Bus is the part of the router the module needs; tests replace it.
type Bus interface {
	Broadcast(typ string, data any)
	ConnCount() int
}

// Module serves the canvas folder and answers the window and the CLI.
type Module struct {
	root    string
	state   *State
	project func(sessionID string) (string, bool)
	srv     *Server
	log     *slog.Logger
	bus     Bus
	timeout time.Duration

	mu      sync.Mutex
	pending map[string]chan proto.CanvasReply
}

// New starts the canvas server. A server that cannot start is logged and the
// module still answers: a canvas that cannot be shown is better than a daemon
// that will not run.
func New(paths home.Paths, project func(string) (string, bool), log *slog.Logger) *Module {
	m := &Module{
		root:    paths.Canvas(),
		state:   OpenState(paths.State()),
		project: project,
		log:     log,
		timeout: DefaultTimeout,
		pending: map[string]chan proto.CanvasReply{},
	}
	srv, err := Start(m.root, log)
	if err != nil {
		log.Warn("canvas server", "root", m.root, "err", err)
		return m
	}
	m.srv = srv
	log.Info("canvas serving", "root", m.root, "port", srv.Port())
	return m
}

func (m *Module) Name() string { return "canvas" }

// Root is the folder canvases live in, for the env every session is given.
func (m *Module) Root() string { return m.root }

// Close stops the server. The daemon exiting would take it anyway; this is
// for tests and an orderly shutdown.
func (m *Module) Close() error {
	if m.srv == nil {
		return nil
	}
	return m.srv.Close()
}

func (m *Module) Register(r *rpc.Router) {
	if m.bus == nil {
		m.bus = r
	}
	r.Handle(proto.MethodCanvasInfo, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		return proto.CanvasWhere{Origin: m.origin(), Root: m.root}, nil
	})
	r.Handle(proto.MethodCanvasList, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		return m.list()
	})
	r.Handle(proto.MethodCanvasRead, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.CanvasRead](data)
		if err != nil {
			return nil, err
		}
		return m.read(req.Name)
	})
	r.Handle(proto.MethodCanvasNew, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.CanvasNew](data)
		if err != nil {
			return nil, err
		}
		return m.make(req)
	})
	r.Handle(proto.MethodCanvasAct, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.CanvasAct](data)
		if err != nil {
			return nil, err
		}
		var done <-chan struct{}
		if c != nil {
			done = c.Done()
		}
		return m.act(ctx, done, req)
	})
	r.Handle("canvas.reply", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		rep, err := rpc.Decode[proto.CanvasReply](data)
		if err != nil {
			return nil, err
		}
		m.reply(rep)
		return struct{}{}, nil
	})
}

func (m *Module) origin() string {
	if m.srv == nil {
		return ""
	}
	return m.srv.Origin()
}

func (m *Module) list() (proto.CanvasListing, error) {
	list, err := List(m.root)
	if err != nil {
		return proto.CanvasListing{}, err
	}
	out := proto.CanvasListing{Root: m.root, Origin: m.origin(), Canvases: []proto.CanvasSummary{}}
	for _, c := range list {
		full, err := Read(m.root, c.Name)
		if err != nil {
			continue
		}
		out.Canvases = append(out.Canvases, proto.CanvasSummary{
			Name: c.Name, Title: c.Title, Pages: len(full.Pages), Frames: c.Frames,
			Modified: c.Mod, Project: m.state.Project(c.Name),
		})
	}
	return out, nil
}

func (m *Module) read(name string) (proto.CanvasDoc, error) {
	if _, err := Name(name); err != nil {
		return proto.CanvasDoc{}, err
	}
	c, err := Read(m.root, name)
	if err != nil {
		return proto.CanvasDoc{}, fmt.Errorf("canvas: no canvas called %q", name)
	}
	origin := m.origin()
	doc := proto.CanvasDoc{Name: c.Name, Title: c.Title, Origin: origin, Modified: c.Mod, Pages: []proto.CanvasPage{}}
	for _, p := range c.Pages {
		page := proto.CanvasPage{Name: p.Name, Title: p.Title, Frames: []proto.CanvasFrame{}}
		for _, f := range p.Frames {
			page.Frames = append(page.Frames, proto.CanvasFrame{
				Name: f.Name, Title: f.Title, W: f.W, H: f.H, Path: f.Path,
				URL: frameURL(origin, f.Path), Modified: f.Mod,
			})
		}
		doc.Pages = append(doc.Pages, page)
	}
	return doc, nil
}

func frameURL(origin, path string) string {
	if origin == "" {
		return ""
	}
	return origin + "/" + path
}

func (m *Module) make(req proto.CanvasNew) (proto.CanvasMade, error) {
	made, err := Make(m.root, m.state, m.projectOf(req.SessionID), req)
	if err != nil {
		return proto.CanvasMade{}, err
	}
	made.URL = frameURL(m.origin(), made.Canvas+"/"+made.Page)
	return made, nil
}

// projectOf is the project a session belongs to, or "" when the command was
// run outside a tab: without one there is no canvas to tie it to, and no
// reason to refuse a second.
func (m *Module) projectOf(sessionID string) string {
	if sessionID == "" || m.project == nil {
		return ""
	}
	p, _ := m.project(sessionID)
	return p
}

// act sends something only the window can do and waits for its answer.
func (m *Module) act(ctx context.Context, callerGone <-chan struct{}, req proto.CanvasAct) (*proto.CanvasActReply, error) {
	if err := Validate(req.Action, req.Args); err != nil {
		return nil, err
	}
	if req.Action == "show" {
		name := ""
		if len(req.Args) > 0 {
			name = req.Args[0]
		}
		if name == "" {
			name = m.state.CanvasFor(m.projectOf(req.SessionID))
		}
		if name == "" {
			return nil, errors.New("canvas show: which canvas? run `canvas list`, or make one with `canvas new TITLE`")
		}
		if _, err := m.read(name); err != nil {
			return nil, err
		}
		page := ""
		if len(req.Args) > 1 {
			page = req.Args[1]
		}
		req.Args = []string{name, page}
		m.state.Remember(m.projectOf(req.SessionID), name)
	}
	// The caller's own connection is one of the attached ones: someone else
	// (the window) must be there too, or nobody will ever answer.
	if m.bus == nil || m.bus.ConnCount() < 2 {
		return nil, ErrNoWindow
	}

	id := newID()
	ch := make(chan proto.CanvasReply, 1)
	m.mu.Lock()
	m.pending[id] = ch
	m.mu.Unlock()
	defer m.forget(id)

	m.bus.Broadcast("canvas.request", proto.CanvasRequest{ID: id, CanvasAct: req})
	t := time.NewTimer(m.timeout)
	defer t.Stop()
	select {
	case rep := <-ch:
		if rep.Error != "" {
			return nil, errors.New(rep.Error)
		}
		out := rep.CanvasActReply
		return &out, nil
	case <-t.C:
		return nil, ErrNoWindow
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-callerGone:
		return nil, errors.New("the command's connection closed")
	}
}

// reply resolves a pending act. Removing it here makes the first reply the
// only one that counts; unknown or late ids find nothing and are dropped.
func (m *Module) reply(rep proto.CanvasReply) {
	m.mu.Lock()
	ch, ok := m.pending[rep.ID]
	delete(m.pending, rep.ID)
	m.mu.Unlock()
	if ok {
		ch <- rep
	}
}

func (m *Module) forget(id string) {
	m.mu.Lock()
	delete(m.pending, id)
	m.mu.Unlock()
}

func (m *Module) pendingCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.pending)
}

func newID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// argCounts is how many arguments each action takes, at most. Checking here
// gives the agent a clear error at once instead of a round trip to the window.
var argCounts = map[string]int{"show": 2}

// Actions is the sorted list of known actions.
func Actions() []string {
	out := make([]string, 0, len(argCounts))
	for a := range argCounts {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// Validate checks the action is known and does not carry more than it takes.
func Validate(action string, args []string) error {
	most, ok := argCounts[action]
	if !ok {
		return fmt.Errorf("unknown canvas action %q (known: %s)", action, strings.Join(Actions(), ", "))
	}
	if len(args) > most {
		return fmt.Errorf("canvas %s takes at most %d argument(s)", action, most)
	}
	return nil
}
