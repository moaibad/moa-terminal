package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"time"
)

// The test binary doubles as a fake ACP agent when MOA_ACP_FAKE is set:
// "ok" answers everything, "hang" never answers session/list, "once"
// exits after its first session/list.
func TestMain(m *testing.M) {
	if mode := os.Getenv("MOA_ACP_FAKE"); mode != "" {
		fakeAgent(mode)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeAgent(mode string) {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var m struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil || m.ID == nil {
			continue
		}
		reply := func(result string) { fmt.Printf(`{"jsonrpc":"2.0","id":%d,"result":%s}`+"\n", *m.ID, result) }
		switch m.Method {
		case "initialize":
			reply(`{}`)
		case "session/list":
			if mode == "hang" {
				continue
			}
			reply(`{"sessions":[{"sessionId":"s1","cwd":"D:/x","title":"T","futureField":1}]}`)
			if mode == "once" {
				return
			}
		}
	}
}

func fake(mode string) Starter {
	return func(ctx context.Context) (*exec.Cmd, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), "MOA_ACP_FAKE="+mode)
		return cmd, nil
	}
}

var quiet = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))

func TestOneShotList(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ss, err := OneShotList(ctx, fake("ok"), quiet, "")
	if err != nil || len(ss) != 1 || ss[0].SessionID != "s1" {
		t.Fatalf("%+v %v", ss, err)
	}
}

func TestCloseFailsPendingCalls(t *testing.T) {
	c := New(fake("hang"), quiet, 0)
	errc := make(chan error, 1)
	go func() {
		_, err := c.ListSessions(context.Background(), "")
		errc <- err
	}()
	// Wait until the list call is waiting on the agent.
	deadline := time.Now().Add(20 * time.Second)
	for {
		c.mu.Lock()
		n := len(c.pending)
		c.mu.Unlock()
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("call never started")
		}
		time.Sleep(20 * time.Millisecond)
	}
	c.Close()
	select {
	case err := <-errc:
		if err == nil {
			t.Fatal("pending call succeeded after Close")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("pending call not failed by Close")
	}
}

func TestDeadAgentIsRestarted(t *testing.T) {
	c := New(fake("once"), quiet, time.Minute)
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := c.ListSessions(ctx, ""); err != nil {
		t.Fatal(err)
	}
	// The agent exits after answering; the client must notice and restart.
	deadline := time.Now().Add(10 * time.Second)
	for {
		c.mu.Lock()
		dead := c.cmd == nil
		c.mu.Unlock()
		if dead {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("dead agent not noticed")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := c.ListSessions(ctx, ""); err != nil {
		t.Fatalf("no restart: %v", err)
	}
}
