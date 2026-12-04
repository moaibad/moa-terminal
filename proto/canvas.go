package proto

// Canvas is moa's design board: folders of standalone HTML files under
// ~/.moa/canvas that an agent writes and the window shows side by side.
//
// Nothing about a canvas is kept outside its folder. A page is a folder, a
// frame is one HTML file, the order comes from their names, a frame's title
// from its <title> and its size from a <meta name="moa-frame">. The frames
// are loaded in iframes from a second, read-only HTTP server on the loopback
// (canvas.info gives its origin), because a page served from the daemon's own
// port would share the daemon's origin.
const (
	MethodCanvasInfo = "canvas.info" // CanvasInfo → CanvasWhere
	MethodCanvasList = "canvas.list" // CanvasInfo → CanvasListing
	MethodCanvasRead = "canvas.read" // CanvasRead → CanvasDoc
	MethodCanvasNew  = "canvas.new"  // CanvasNew → CanvasMade
	MethodCanvasAct  = "canvas.act"  // CanvasAct → CanvasActReply
)

// CanvasInfo asks where canvases live and how to load them. It carries no
// fields today; it exists so the message can gain some without a new type.
type CanvasInfo struct{}

// CanvasWhere is the origin every frame URL is built on (it already holds the
// server's token) and the folder the files are in, which an agent is told so
// it can write there with its own tools.
type CanvasWhere struct {
	Origin string `json:"origin"`
	Root   string `json:"root"`
}

type CanvasListing struct {
	Canvases []CanvasSummary `json:"canvases"`
	Root     string          `json:"root"`
	Origin   string          `json:"origin"`
}

// CanvasSummary is one canvas without its pages: enough for a gallery.
type CanvasSummary struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	Pages    int    `json:"pages"`
	Frames   int    `json:"frames"`
	Modified int64  `json:"modified"` // newest mtime under it, in ms
	Project  string `json:"project,omitempty"`
}

type CanvasRead struct {
	Name string `json:"name"`
}

// CanvasDoc is one canvas with its pages and frames, in the order the board
// lays them out.
type CanvasDoc struct {
	Name     string       `json:"name"`
	Title    string       `json:"title"`
	Origin   string       `json:"origin"`
	Pages    []CanvasPage `json:"pages"`
	Modified int64        `json:"modified"`
}

type CanvasPage struct {
	Name   string        `json:"name"`
	Title  string        `json:"title"`
	Frames []CanvasFrame `json:"frames"`
}

// CanvasFrame is one design option. URL is ready to put in an iframe; Path is
// what to join to the canvas root to reach the file itself.
type CanvasFrame struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	W        int    `json:"w"`
	H        int    `json:"h"`
	Path     string `json:"path"`
	URL      string `json:"url"`
	Modified int64  `json:"modified"`
}

// CanvasNew makes a canvas, a page in one, or both. Title is what the thing
// is called; the folder name is made from it. SessionID says which project
// asked, so a second canvas for a project that already has one is refused
// unless Separate says the user meant it.
type CanvasNew struct {
	SessionID string `json:"sessionId,omitempty"`
	Canvas    string `json:"canvas,omitempty"` // an existing canvas to add a page to
	Title     string `json:"title"`
	Page      bool   `json:"page,omitempty"`     // make a page rather than a canvas
	Separate  bool   `json:"separate,omitempty"` // make one even though the project has one
}

// CanvasMade says where the new folders are, as paths an agent can write to.
type CanvasMade struct {
	Canvas string `json:"canvas"`
	Page   string `json:"page,omitempty"`
	Dir    string `json:"dir"` // absolute, the folder to write frames into
	URL    string `json:"url,omitempty"`
}

// CanvasAct is something only the window can do: put a canvas on the board.
// It reaches the window the way a Browser action does, as a canvas.request
// event answered by canvas.reply.
type CanvasAct struct {
	SessionID string   `json:"sessionId"`
	Action    string   `json:"action"`
	Args      []string `json:"args,omitempty"`
}

type CanvasActReply struct {
	Text string `json:"text,omitempty"`
}

// CanvasRequest is the event the daemon sends the window for an act.
type CanvasRequest struct {
	ID string `json:"id"`
	CanvasAct
}

// CanvasReply is the window's answer to a CanvasRequest.
type CanvasReply struct {
	ID    string `json:"id"`
	Error string `json:"error,omitempty"`
	CanvasActReply
}
