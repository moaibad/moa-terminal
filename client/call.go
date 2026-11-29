package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/coder/websocket"

	"moa/proto"
)

// envelope mirrors daemon/rpc.Envelope, the frame on /ws/control: requests
// carry an id, the reply echoes it, events have none.
type envelope struct {
	ID    string          `json:"id,omitempty"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// callReadLimit leaves room for a screenshot (base64) in a reply; the
// library's 32 KB default would cut it off.
const callReadLimit = 64 << 20

// Call sends one request over a fresh control connection and returns the
// reply's data. Events the daemon broadcasts meanwhile are skipped. The
// token goes in a header (not the URL) so it never lands in a log line; a Go
// client sends no Origin, which the daemon's origin check lets through.
func Call(ctx context.Context, info proto.DaemonInfo, typ string, data any) (json.RawMessage, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	u := "ws://127.0.0.1:" + strconv.Itoa(info.Port) + "/ws/control"
	ws, _, err := websocket.Dial(ctx, u, &websocket.DialOptions{
		HTTPHeader:      http.Header{"X-Moa-Token": {info.Token}},
		CompressionMode: websocket.CompressionDisabled,
	})
	if err != nil {
		return nil, err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(callReadLimit)

	const id = "1" // one request per connection, so any id is unique
	req, _ := json.Marshal(envelope{ID: id, Type: typ, Data: payload})
	if err := ws.Write(ctx, websocket.MessageText, req); err != nil {
		return nil, err
	}
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return nil, err
		}
		var env envelope
		if json.Unmarshal(b, &env) != nil || env.ID != id {
			continue
		}
		ws.Close(websocket.StatusNormalClosure, "")
		if env.Error != "" {
			return nil, errors.New(env.Error)
		}
		return env.Data, nil
	}
}
