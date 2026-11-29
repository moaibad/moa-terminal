package client

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"moa/proto"
)

// fakeDaemon answers one request on /ws/control the way the daemon frames
// it, sending an unrelated event first (the caller must skip it).
func fakeDaemon(t *testing.T, answer func(req envelope) envelope) proto.DaemonInfo {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/control" || r.Header.Get("X-Moa-Token") != "tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ws, err := websocket.Accept(w, r, nil) // default origin check, as a Go client sends none
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer ws.CloseNow()
		ctx := r.Context()
		_, b, err := ws.Read(ctx)
		if err != nil {
			return
		}
		var req envelope
		_ = json.Unmarshal(b, &req)
		ev, _ := json.Marshal(envelope{Type: "browser.request", Data: json.RawMessage(`{"id":"x"}`)})
		_ = ws.Write(ctx, websocket.MessageText, ev)
		rep, _ := json.Marshal(answer(req))
		_ = ws.Write(ctx, websocket.MessageText, rep)
		_, _, _ = ws.Read(ctx) // until the client closes
	}))
	t.Cleanup(srv.Close)
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	return proto.DaemonInfo{Port: port, Token: "tok"}
}

func TestCallReturnsReplyData(t *testing.T) {
	big := strings.Repeat("A", 100<<10) // past the library's default read limit
	info := fakeDaemon(t, func(req envelope) envelope {
		if req.Type != "browser.act" || !strings.Contains(string(req.Data), `"action":"reload"`) {
			t.Errorf("request = %+v", req)
		}
		return envelope{ID: req.ID, Type: req.Type, Data: json.RawMessage(`{"data":"` + big + `"}`)}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := Call(ctx, info, "browser.act", proto.BrowserAct{SessionID: "s1", Action: "reload"})
	if err != nil {
		t.Fatal(err)
	}
	var rep proto.BrowserActReply
	if err := json.Unmarshal(data, &rep); err != nil || rep.Data != big {
		t.Fatalf("reply len %d, err %v", len(rep.Data), err)
	}
}

func TestCallReturnsError(t *testing.T) {
	info := fakeDaemon(t, func(req envelope) envelope {
		return envelope{ID: req.ID, Type: req.Type, Error: "unknown session s9"}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := Call(ctx, info, "browser.act", proto.BrowserAct{SessionID: "s9", Action: "reload"})
	if err == nil || err.Error() != "unknown session s9" {
		t.Fatalf("err = %v", err)
	}
}

func TestCallBadToken(t *testing.T) {
	info := fakeDaemon(t, func(req envelope) envelope { return envelope{ID: req.ID} })
	info.Token = "wrong"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Call(ctx, info, "browser.act", nil); err == nil {
		t.Fatal("expected an error with a wrong token")
	}
}
