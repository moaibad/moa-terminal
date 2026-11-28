package usage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"

	"moa/core/config"
	"moa/core/home"
	"moa/proto"
)

func testModule(t *testing.T, usageJSON string) (*Module, *bytes.Buffer) {
	paths := home.Paths{Root: t.TempDir()}
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	cfg := config.NewService(paths, nil, nil)
	if usageJSON != "" {
		if err := os.WriteFile(paths.State()+"/usage.json", []byte(usageJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var logs bytes.Buffer
	return New(cfg, nil, nil, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

func TestFailedFirstPollSendsEmptyList(t *testing.T) {
	m, _ := testModule(t, "")
	m.store("agy", nil, "agy not found")
	b, _ := json.Marshal(m.byProv["agy"])
	if !strings.Contains(string(b), `"windows":[]`) {
		t.Fatalf("got %s", b)
	}
}

func TestNullWindowsFromDiskBecomeEmpty(t *testing.T) {
	m, _ := testModule(t, `{"agy":{"profileId":"","windows":null,"updatedAt":"x"}}`)
	if w := m.byProv["agy"].Windows; w == nil {
		t.Fatal("windows still nil")
	}
}

func TestCorruptFileIsLogged(t *testing.T) {
	m, logs := testModule(t, `{"agy": [`)
	if len(m.byProv) != 0 || !strings.Contains(logs.String(), "usage.json") {
		t.Fatalf("byProv=%v logs=%q", m.byProv, logs.String())
	}
}

func TestStoreWritesOnlyOnChange(t *testing.T) {
	m, _ := testModule(t, "")
	ws := []proto.UsageWindow{{Group: "claude", Name: "5 hours", Pct: 10, Kind: "used"}}
	m.store("claude", ws, "")
	m.store("claude", append([]proto.UsageWindow(nil), ws...), "")
	if m.writeSeq != 1 {
		t.Fatalf("writes: %d", m.writeSeq)
	}
	ws2 := []proto.UsageWindow{{Group: "claude", Name: "5 hours", Pct: 11, Kind: "used"}}
	m.store("claude", ws2, "")
	if m.writeSeq != 2 {
		t.Fatalf("writes: %d", m.writeSeq)
	}
}

// Several claude sessions post statuslines at once; the file must end up
// whole and with the newest numbers.
func TestConcurrentStores(t *testing.T) {
	m, logs := testModule(t, "")
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m.store(fmt.Sprintf("p%d", i%4), []proto.UsageWindow{{Name: "w", Pct: float64(i)}}, "")
		}(i)
	}
	wg.Wait()
	var onDisk map[string]proto.ProfileUsage
	if err := config.ReadJSON(m.file(), &onDisk); err != nil {
		t.Fatalf("usage.json: %v (logs %q)", err, logs.String())
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range m.byProv {
		if onDisk[k].Windows[0].Pct != v.Windows[0].Pct {
			t.Fatalf("%s: disk %v, memory %v", k, onDisk[k], v)
		}
	}
}
