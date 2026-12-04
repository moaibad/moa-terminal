package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"moa/core/home"
	"moa/daemon/rpc"
	"moa/proto"
)

type fakeBus struct {
	conns int
	sent  []any
}

func (b *fakeBus) Broadcast(typ string, data any) { b.sent = append(b.sent, data) }
func (b *fakeBus) ConnCount() int                 { return b.conns }

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// testModule builds a module over a temporary moa home, with one session
// "s1" in project "okanote".
func testModule(t *testing.T) *Module {
	t.Helper()
	root := t.TempDir()
	paths := home.Paths{Root: root}
	m := New(paths, func(id string) (string, bool) {
		if id == "s1" {
			return "okanote", true
		}
		return "", false
	}, quietLog())
	t.Cleanup(func() { m.Close() })
	return m
}

func TestModuleServesWhatItLists(t *testing.T) {
	m := testModule(t)
	made, err := m.make(proto.CanvasNew{SessionID: "s1", Title: "Files & Git"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, m.root, filepath.ToSlash(filepath.Join(made.Canvas, made.Page, "a-rail.html")), frame("Rail panel", "900x600", "<p>x</p>"))

	list, err := m.list()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Canvases) != 1 {
		t.Fatalf("canvases = %+v", list.Canvases)
	}
	c := list.Canvases[0]
	if c.Name != "files-and-git" || c.Pages != 1 || c.Frames != 1 || c.Project != "okanote" {
		t.Errorf("summary = %+v", c)
	}

	doc, err := m.read("files-and-git")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) != 1 || len(doc.Pages[0].Frames) != 1 {
		t.Fatalf("doc = %+v", doc)
	}
	f := doc.Pages[0].Frames[0]
	if f.Title != "Rail panel" || f.W != 900 || f.H != 600 {
		t.Errorf("frame = %+v", f)
	}
	// Every frame URL must be one the board can actually load.
	if !strings.HasPrefix(f.URL, doc.Origin+"/") {
		t.Fatalf("url %q is not under the origin %q", f.URL, doc.Origin)
	}
	resp, body := get(t, f.URL)
	if resp.StatusCode != 200 || !strings.Contains(body, "<p>x</p>") {
		t.Errorf("GET %s = %d, %q", f.URL, resp.StatusCode, body)
	}
}

func TestModuleReadRefusesWhatIsNotACanvas(t *testing.T) {
	m := testModule(t)
	for _, name := range []string{"", "..", "../etc", "nope", "a/b"} {
		if _, err := m.read(name); err == nil {
			t.Errorf("read(%q) was allowed", name)
		}
	}
}

func TestActNeedsAWindow(t *testing.T) {
	m := testModule(t)
	if _, err := m.make(proto.CanvasNew{SessionID: "s1", Title: "Board"}); err != nil {
		t.Fatal(err)
	}
	m.bus = &fakeBus{conns: 1} // only the caller is attached
	_, err := m.act(context.Background(), nil, proto.CanvasAct{SessionID: "s1", Action: "show"})
	if !errors.Is(err, ErrNoWindow) {
		t.Fatalf("err = %v, want ErrNoWindow", err)
	}
}

func TestActValidation(t *testing.T) {
	m := testModule(t)
	m.bus = &fakeBus{conns: 2}
	cases := []struct {
		act  proto.CanvasAct
		want string
	}{
		{proto.CanvasAct{SessionID: "s1", Action: "dance"}, "unknown canvas action"},
		{proto.CanvasAct{SessionID: "s1", Action: "show", Args: []string{"a", "b", "c"}}, "at most"},
		{proto.CanvasAct{SessionID: "s1", Action: "show"}, "which canvas"},
		{proto.CanvasAct{SessionID: "s1", Action: "show", Args: []string{"missing"}}, "no canvas called"},
	}
	for _, c := range cases {
		_, err := m.act(context.Background(), nil, c.act)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err = %v, want %q", c.act, err, c.want)
		}
	}
}

func TestActTimesOutWhenTheWindowIsSilent(t *testing.T) {
	m := testModule(t)
	if _, err := m.make(proto.CanvasNew{SessionID: "s1", Title: "Board"}); err != nil {
		t.Fatal(err)
	}
	bus := &fakeBus{conns: 2}
	m.bus = bus
	m.timeout = 30 * time.Millisecond
	_, err := m.act(context.Background(), nil, proto.CanvasAct{SessionID: "s1", Action: "show", Args: []string{"board"}})
	if !errors.Is(err, ErrNoWindow) {
		t.Fatalf("err = %v, want ErrNoWindow", err)
	}
	if len(bus.sent) != 1 {
		t.Errorf("broadcasts = %d, want 1", len(bus.sent))
	}
	// A request that timed out must not be left waiting for a late reply.
	if n := m.pendingCount(); n != 0 {
		t.Errorf("pending = %d, want 0", n)
	}
}

func TestShowThroughTheRouter(t *testing.T) {
	m := testModule(t)
	made, err := m.make(proto.CanvasNew{SessionID: "s1", Title: "Board"})
	if err != nil {
		t.Fatal(err)
	}
	r := rpc.NewRouter(quietLog())
	m.Register(r)
	window, caller := rpc.NewConn(), rpc.NewConn()
	r.Attach(window)
	r.Attach(caller)

	go func() {
		env := <-window.Outbox()
		var req proto.CanvasRequest
		_ = json.Unmarshal(env.Data, &req)
		data, _ := json.Marshal(proto.CanvasReply{ID: req.ID, CanvasActReply: proto.CanvasActReply{Text: "showing " + req.Args[0]}})
		r.Dispatch(context.Background(), window, rpc.Envelope{ID: "w1", Type: "canvas.reply", Data: data})
	}()

	data, _ := json.Marshal(proto.CanvasAct{SessionID: "s1", Action: "show"})
	rep := r.Dispatch(context.Background(), caller, rpc.Envelope{ID: "c1", Type: proto.MethodCanvasAct, Data: data})
	if rep.Error != "" {
		t.Fatalf("act: %s", rep.Error)
	}
	var out proto.CanvasActReply
	if err := json.Unmarshal(rep.Data, &out); err != nil {
		t.Fatal(err)
	}
	// With no canvas named, the project's own one is what shows.
	if out.Text != "showing "+made.Canvas {
		t.Errorf("reply = %q, want %q", out.Text, "showing "+made.Canvas)
	}
}

func TestInfoAndListThroughTheRouter(t *testing.T) {
	m := testModule(t)
	r := rpc.NewRouter(quietLog())
	m.Register(r)
	c := rpc.NewConn()
	r.Attach(c)

	rep := r.Dispatch(context.Background(), c, rpc.Envelope{ID: "1", Type: proto.MethodCanvasInfo})
	if rep.Error != "" {
		t.Fatalf("info: %s", rep.Error)
	}
	var where proto.CanvasWhere
	if err := json.Unmarshal(rep.Data, &where); err != nil {
		t.Fatal(err)
	}
	if where.Root != m.root || !strings.HasPrefix(where.Origin, "http://127.0.0.1:") {
		t.Errorf("where = %+v", where)
	}

	// An empty root is an empty list, not an error: a first run has none.
	rep = r.Dispatch(context.Background(), c, rpc.Envelope{ID: "2", Type: proto.MethodCanvasList})
	if rep.Error != "" {
		t.Fatalf("list: %s", rep.Error)
	}
	var listing proto.CanvasListing
	if err := json.Unmarshal(rep.Data, &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Canvases) != 0 {
		t.Errorf("canvases = %+v", listing.Canvases)
	}
}

func TestToolHelpTellsTheAgentWhoWritesWhat(t *testing.T) {
	help := Tool().Help()
	// The one thing an agent must not get wrong: moa makes folders, the
	// agent writes the HTML.
	for _, want := range []string{"moa-frame", "tokens.css", "<title>", "--separate", "$MOA_CANVAS_HOME", "01-", "a-"} {
		if !strings.Contains(help, want) {
			t.Errorf("the agent is never told about %q", want)
		}
	}
	if strings.Contains(help, "moa's window must be open") {
		t.Error("only show needs the window; the tool must not claim all of it does")
	}
}
