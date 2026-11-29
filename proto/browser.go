package proto

// The Browser pane is a native web view in moa's window, so only the window
// can act on it. An agent's `moa_daemon browser …` reaches it through the
// daemon: browser.act (from the command) becomes a browser.request event to
// the window, which answers with browser.reply.

// BrowserAct is one action on a session's Browser pane.
//   - open URL: a URL, a host ("example.com"), or a path of the session's
//     dev server ("/settings")
//   - snapshot: the page's title, address, text and numbered controls
//   - click REF / fill REF TEXT: a control by its snapshot number or a CSS
//     selector
//   - screenshot: a PNG of the page (BrowserActReply.Data)
//   - back, forward, reload
type BrowserAct struct {
	SessionID string   `json:"sessionId"`
	Action    string   `json:"action"`
	Args      []string `json:"args,omitempty"`
}

type BrowserActReply struct {
	Text string `json:"text,omitempty"`
	Data string `json:"data,omitempty"` // base64; a screenshot's PNG
	Mime string `json:"mime,omitempty"`
}

// BrowserRequest is the event the daemon sends the window for an act.
type BrowserRequest struct {
	ID string `json:"id"`
	BrowserAct
}

// BrowserReply is the window's answer to a BrowserRequest.
type BrowserReply struct {
	ID    string `json:"id"`
	Error string `json:"error,omitempty"`
	BrowserActReply
}
