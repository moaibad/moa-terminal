package history

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"moa/core/config"
	"moa/core/home"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/proto"
)

// testModule gives a project with an agy profile and no agy binary, so a
// listing that is not held fails instead of starting a process.
func testModule(t *testing.T, busy bool) *Module {
	root := t.TempDir()
	paths := home.Paths{Root: root}
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	code := filepath.Join(root, "code")
	if err := os.MkdirAll(filepath.Join(code, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	write := func(name, body string) {
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(paths.DeviceFile(), `{"codeRoot":`+q(code)+`}`)
	write(paths.ConfigFile(), `{"projects":[{"id":"pr","path":"proj"}],"profiles":[{"id":"ag","provider":"agy"}]}`)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.NewService(paths, nil, nil)
	reg := registry.New(providers.Deps{Paths: paths, Log: log, Env: func() launcher.Env { return launcher.Env{} },
		Resolve: func(string) (launcher.Command, error) { return launcher.Command{}, errors.New("no agy here") }})
	return New(cfg, reg, nil, nil, func(string, string) bool { return busy })
}

func TestAutoListingIsHeldWhileTheAgentWorks(t *testing.T) {
	req := proto.HistoryList{ProjectID: "pr", ProfileID: "ag", Auto: true}
	list, err := testModule(t, true).List(context.Background(), req)
	if err != nil || len(list) != 0 {
		t.Fatalf("a held listing must answer from the cache: %v, %v", list, err)
	}
}

func TestAListingTheUserAskedForIsNeverHeld(t *testing.T) {
	// Both reach the provider, which has no agy to run: the error is the
	// proof that the gate did not swallow them.
	for _, req := range []proto.HistoryList{
		{ProjectID: "pr", ProfileID: "ag"},             // the user asked
		{ProjectID: "pr", ProfileID: "ag", Auto: true}, // automatic, idle agent
	} {
		busy := !req.Auto // the user's listing goes out even while busy
		if _, err := testModule(t, busy).List(context.Background(), req); err == nil {
			t.Fatalf("want the listing to reach the provider: %+v", req)
		}
	}
}
