package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"moa/core/launcher"
	"moa/proto"
)

// The command probe asks claude itself which slash commands a folder has
// (plugins, skills, MCP prompts included). `claude -p` prints
// them in its first stream-json record, before any model call. The old
// trick's prompt, /cost, is no longer a local command (2.1.332 sent it to
// the model: $0.11 a run), so the probe names a model that does not exist:
// claude rejects it locally after the init record (verified: no API call,
// $0), and the probe stops reading at init anyway.
const (
	probeModel    = "moa-command-probe-no-such-model"
	probeCacheFor = 10 * time.Minute
	probeRetryFor = time.Minute // after a failed run
	probeBudget   = 45 * time.Second
	maxProbeLine  = 4 << 20 // the init record lists every tool and skill
)

type probeEntry struct {
	at   time.Time
	ok   bool
	list []proto.CommandOption
	run  chan struct{} // closed when the running probe ends; nil when idle
}

// probes caches one probe per project folder, one run at a time each.
var probes = struct {
	mu sync.Mutex
	by map[string]*probeEntry
}{by: map[string]*probeEntry{}}

// probedCommands returns claude's own list for dir, waiting for a run until
// ctx ends. A caller that gives up gets nil; the run continues and fills the
// cache for the next one.
func (p *Provider) probedCommands(ctx context.Context, dir string) ([]proto.CommandOption, error) {
	if p.deps.Resolve == nil {
		return nil, nil // no way to find claude (tests): the hand-written list stands
	}
	run := p.startProbe(dir)
	if run == nil {
		probes.mu.Lock()
		e := probes.by[dir]
		probes.mu.Unlock()
		return e.list, probeErr(e.ok)
	}
	select {
	case <-run:
		probes.mu.Lock()
		e := probes.by[dir]
		probes.mu.Unlock()
		return e.list, probeErr(e.ok)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// startProbe starts a run for dir unless a fresh result is cached (then it
// returns nil) and returns the channel that closes when the run ends.
func (p *Provider) startProbe(dir string) chan struct{} {
	probes.mu.Lock()
	defer probes.mu.Unlock()
	e := probes.by[dir]
	if e == nil {
		e = &probeEntry{}
		probes.by[dir] = e
	}
	if e.run != nil {
		return e.run
	}
	if !e.at.IsZero() && (e.ok && time.Since(e.at) < probeCacheFor || !e.ok && time.Since(e.at) < probeRetryFor) {
		return nil
	}
	e.run = make(chan struct{})
	go p.runProbe(dir, e.run)
	return e.run
}

func probeErr(ok bool) error {
	if ok {
		return nil
	}
	return fmt.Errorf("claude gave no command list")
}

func (p *Provider) runProbe(dir string, done chan struct{}) {
	list, err := p.readProbe(dir)
	probes.mu.Lock()
	e := probes.by[dir]
	e.at, e.list, e.ok, e.run = time.Now(), list, err == nil && len(list) > 0, nil
	probes.mu.Unlock()
	if err != nil && p.deps.Log != nil {
		p.deps.Log.Debug("claude command probe", "dir", dir, "err", err)
	}
	close(done)
}

// readProbe runs claude in the project folder (its project commands and
// skills count) with hooks and MCP servers off and nothing saved.
func (p *Provider) readProbe(dir string) ([]proto.CommandOption, error) {
	bin, err := p.deps.Resolve("claude")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeBudget)
	defer cancel()
	args := []string{"-p", "--output-format", "stream-json", "--verbose",
		"--no-session-persistence", "--strict-mcp-config",
		"--settings", `{"disableAllHooks":true}`, "--model", probeModel, "."}
	cmd := launcher.Exec(ctx, bin, args, p.deps.Env(), dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := launcher.Start(cmd); err != nil {
		return nil, err
	}
	// Stop it once the init record is read: nothing after it is needed.
	defer func() { cancel(); _ = cmd.Wait() }()
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64<<10), maxProbeLine)
	for sc.Scan() {
		if list, ok := ParseInit(sc.Bytes()); ok {
			return list, nil
		}
	}
	return nil, fmt.Errorf("no init record: %v", sc.Err())
}

// ParseInit reads the command names from a stream-json init record. Other
// records, and fields it doesn't know, are ignored.
func ParseInit(line []byte) ([]proto.CommandOption, bool) {
	var rec struct {
		Type          string   `json:"type"`
		Subtype       string   `json:"subtype"`
		SlashCommands []string `json:"slash_commands"`
		Terminal      []string `json:"terminal_slash_commands"`
		Skills        []string `json:"skills"`
	}
	if json.Unmarshal(line, &rec) != nil || rec.Type != "system" || rec.Subtype != "init" {
		return nil, false
	}
	skill := map[string]bool{}
	for _, s := range rec.Skills {
		skill[s] = true
	}
	var out []proto.CommandOption
	for _, name := range append(rec.SlashCommands, rec.Terminal...) {
		// "__name" commands are claude's internals, not for typing.
		if !validCommand(name) || strings.HasPrefix(name, "_") {
			continue
		}
		src := "built-in"
		switch {
		case skill[name]:
			src = "skill"
		case strings.Contains(name, ":"):
			src = "plugin"
		}
		out = append(out, proto.CommandOption{Name: name, Source: src})
	}
	return out, true
}

func validCommand(s string) bool {
	if s == "" || len(s) > 96 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == ':' || r == '.') {
			return false
		}
	}
	return true
}
