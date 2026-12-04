package sessions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"sync"
	"time"

	"moa/core/config"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/core/pty"
	"moa/proto"
)

var errNotRunning = errors.New("session is not running")

// optionRe is what a model or effort may look like ("" = default), e.g.
// "opus", "gemini-4-hydrogen-high", "9router/claude-opus-4.6", "opus[1m]".
// The first character is alphanumeric so a value can never pose as a flag.
var optionRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/\[\]-]{0,119}$`)

// resumeRe is what an agent conversation id may look like (claude and agy
// UUIDs, opencode "ses_..."); it becomes a command-line argument too.
var resumeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

func validOption(v string) bool { return v == "" || optionRe.MatchString(v) }

// validateCreate checks everything in a create request that ends up on the
// agent's command line, which a .cmd shim re-parses through cmd.exe.
func validateCreate(req *proto.SessionCreate) error {
	if req.Mode != proto.ModeResume {
		req.ResumeID = "" // only a resume passes it on
	} else if req.ResumeID != "" && !resumeRe.MatchString(req.ResumeID) {
		return fmt.Errorf("invalid conversation id")
	}
	if !validOption(req.Model) || !validOption(req.Effort) {
		return fmt.Errorf("invalid model or effort")
	}
	return nil
}

// Manager owns all sessions.
type Manager struct {
	cfg  *config.Service
	reg  *registry.Registry
	log  *slog.Logger
	env  func() launcher.Env
	emit func(typ string, data any)

	// instructions is moa's agent kit as markdown, the same for every
	// session: what moa itself lets an agent do (see core/agentkit).
	instructions string

	emitMu sync.Mutex // orders session events; guards Session.removed

	mu       sync.Mutex
	sessions map[string]*Session
	order    []string
}

func NewManager(cfg *config.Service, reg *registry.Registry, env func() launcher.Env, log *slog.Logger) *Manager {
	return &Manager{cfg: cfg, reg: reg, env: env, log: log, sessions: map[string]*Session{}, emit: func(string, any) {}}
}

// WithInstructions gives the manager moa's agent kit, rendered once by the
// wiring. Every session the manager starts hands it to its provider.
func (m *Manager) WithInstructions(text string) *Manager {
	m.instructions = text
	return m
}

func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	return s, ok
}

// List returns sessions in creation order.
func (m *Manager) List() []*Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Session, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.sessions[id])
	}
	return out
}

// RunningCount is used by the daemon's idle shutdown.
func (m *Manager) RunningCount() int {
	n := 0
	for _, s := range m.List() {
		if s.Running() {
			n++
		}
	}
	return n
}

// Create starts a new agent session.
func (m *Manager) Create(ctx context.Context, req proto.SessionCreate) (proto.SessionCreateReply, error) {
	// Resuming a conversation that is already open would put two agents on
	// the same transcript; focus the existing tab instead.
	if req.Mode == proto.ModeResume && req.ResumeID != "" {
		for _, s := range m.List() {
			info := s.Info()
			if info.AgentSessionID == req.ResumeID && info.State == proto.StateRunning {
				return proto.SessionCreateReply{Session: info, AlreadyOpen: true}, nil
			}
		}
	}
	c := m.cfg.Current()
	project, ok := c.Project(req.ProjectID)
	if !ok {
		return proto.SessionCreateReply{}, fmt.Errorf("project %q is not in the config", req.ProjectID)
	}
	if project.Missing {
		return proto.SessionCreateReply{}, fmt.Errorf("project folder not found: %s", project.Dir)
	}
	profile, ok := c.Profile(req.ProfileID)
	if !ok {
		return proto.SessionCreateReply{}, fmt.Errorf("profile %q is not in the config", req.ProfileID)
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return proto.SessionCreateReply{}, fmt.Errorf("unknown provider: %s", profile.Provider)
	}
	if req.Mode == "" {
		req.Mode = proto.ModeNew
	}
	// An agent that ignores --model on resume would only make the tab claim
	// a model it isn't using.
	if ms, ok := prov.(providers.ModelSticky); ok && ms.ResumeKeepsModel() && (req.Mode == proto.ModeResume || req.Mode == proto.ModeContinue) {
		req.Model, req.Effort = "", ""
	}
	if err := validateCreate(&req); err != nil {
		return proto.SessionCreateReply{}, err
	}
	if err := providers.CheckPermission(prov, req.Permission, profile.SkipPermissions); err != nil {
		return proto.SessionCreateReply{}, err
	}

	id := newID()
	stateDir := m.cfg.Paths().SessionState(id)
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return proto.SessionCreateReply{}, err
	}
	env := m.env()
	env.Set("MOA_SESSION_ID", id)
	env.Set("MOA_HOME", m.cfg.Paths().Root)
	env.Set("MOA_CANVAS_HOME", m.cfg.Paths().Canvas())
	env.Set("TERM", "xterm-256color")
	env.Set("COLORTERM", "truecolor")
	// moa's own commands (moa_daemon browser …) are on PATH when moa is
	// installed, so an agent can run what its instructions name. The
	// instructions also carry the full path, for a profile that rebuilds
	// PATH or a build that was never installed.
	addMoaBin(&env, m.cfg.Paths().Bin())

	spec, err := prov.Launch(ctx, providers.LaunchRequest{
		Project: project, Profile: profile, Mode: req.Mode, ResumeID: req.ResumeID,
		MoaSessionID: id, Env: env, StateDir: stateDir, Model: req.Model, Effort: req.Effort,
		Permission: req.Permission, AddDirs: []string{m.cfg.Paths().Attachments()},
		Instructions: m.instructions,
	})
	if err != nil {
		_ = os.RemoveAll(stateDir)
		return proto.SessionCreateReply{}, err
	}
	args := append(append([]string{}, spec.Binary.Prefix...), spec.Args...)
	m.log.Info("session start", "id", id, "provider", prov.ID(), "bin", spec.Binary.Resolved, "args", args, "dir", project.Dir)

	const cols, rows = 120, 32
	proc, err := pty.Start(spec.Binary.Path, args, spec.Env.List(), project.Dir, cols, rows)
	if err != nil {
		_ = os.RemoveAll(stateDir)
		return proto.SessionCreateReply{}, fmt.Errorf("failed to start %s: %w", spec.Binary.Resolved, err)
	}
	if err := proc.TreeError(); err != nil {
		m.log.Warn("session job", "id", id, "err", err) // its children may outlive a kill
	}
	now := time.Now()
	s := &Session{
		provider: prov,
		info: proto.Session{
			ID: id, ProjectID: project.ID, ProfileID: profile.ID, Provider: prov.ID(),
			Title: project.Name + " · " + profile.Name, Mode: req.Mode, AgentSessionID: spec.AgentSessionID,
			State: proto.StateRunning, CreatedAt: now.UTC().Format(time.RFC3339),
			Model: req.Model, Effort: req.Effort, Permission: req.Permission,
		},
		ref:  providers.SessionRef{MoaID: id, ProjectDir: project.Dir, Mode: req.Mode, Meta: spec.Meta, StartedAt: now},
		proc: proc, out: newRing(c.RingBufferBytes), subs: map[int]chan []byte{},
		cols: cols, rows: rows, scr: newScreen(cols, rows), done: make(chan struct{}),
	}
	m.mu.Lock()
	m.sessions[id] = s
	m.order = append(m.order, id)
	m.mu.Unlock()

	go s.pump()
	go m.wait(s)
	if _, ok := prov.(providers.SessionResolver); ok {
		go m.resolveLoop(s)
	}
	if tp, ok := prov.(providers.TitleProvider); ok {
		go m.titleLoop(s, tp)
	}
	if mp, ok := prov.(providers.ModelPoller); ok {
		go m.modelLoop(s, mp)
	}
	info := s.Info()
	m.emit("session.created", info)
	return proto.SessionCreateReply{Session: info}, nil
}

func (m *Manager) wait(s *Session) {
	code := s.proc.Wait()
	// Give the reader a moment to drain the last output before closing.
	time.Sleep(200 * time.Millisecond)
	s.proc.Close()
	if s.scr != nil {
		s.scr.close() // ends its reply drain
	}
	s.mu.Lock()
	s.info.State = proto.StateExited
	s.info.ExitCode = code
	s.mu.Unlock()
	m.log.Info("session exit", "id", s.info.ID, "code", code)
	// Announce the exit before Remove (waiting on done) announces the
	// removal, or a client would re-add the closed tab as exited.
	m.emitUpdated(s)
	close(s.done)
}

// probeHeld holds back a background read that starts an agent process of
// its own while the agent is working: for agy such a read cancels the
// pending tool step of the running turn and kills it (see
// providers.IdleOnlyProbe). A read the user asked for (History) is not
// paced here.
func probeHeld(s *Session) bool {
	idle := providers.ProbeHold(s.provider)
	return idle > 0 && time.Since(s.LastOutput()) < idle
}

// ProbeBusy reports that a session of this provider is working in dir, so a
// background read that starts an agent process of its own must wait.
func (m *Manager) ProbeBusy(provider, dir string) bool {
	for _, s := range m.List() {
		if s.provider.ID() != provider || s.Ref().ProjectDir != dir || !s.Running() {
			continue
		}
		if probeHeld(s) {
			return true
		}
	}
	return false
}

// resolveLoop learns the agent's own session id for providers that cannot
// tell us up front, and keeps checking (the user may start /new in the TUI).
// While unresolved it asks only after new output (a conversation appears once
// the user sends something, which prints) or every 30 s: an ask may start an
// agent process (agy lists through a one-shot `agy acp`).
// boundAskEvery paces the checks of a bound tab: agy lists conversations
// through a one-shot `agy acp`.
const boundAskEvery = 15 * time.Second

func (m *Manager) resolveLoop(s *Session) {
	r := s.provider.(providers.SessionResolver)
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	var seenOutput, lastAsk time.Time
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
		}
		if probeHeld(s) {
			continue
		}
		ref := s.Ref()
		out := s.LastOutput()
		if ref.AgentSessionID == "" && !lastAsk.IsZero() && !out.After(seenOutput) && time.Since(lastAsk) < 30*time.Second {
			continue
		}
		// Bound: only a /clear or /new can change it, and that prints.
		if ref.AgentSessionID != "" && (!out.After(seenOutput) || time.Since(lastAsk) < boundAskEvery) {
			continue
		}
		seenOutput, lastAsk = out, time.Now()
		ref.Taken = m.takenAgentIDs(s)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		info, ok, err := r.ResolveSession(ctx, ref)
		cancel()
		if err != nil {
			m.log.Debug("resolve session", "id", ref.MoaID, "err", err)
		}
		if !ok {
			continue
		}
		resolveMu.Lock()
		free := info.AgentSessionID == ref.AgentSessionID || !m.takenAgentIDs(s)[info.AgentSessionID]
		if free {
			m.SetSessionInfo(ref.MoaID, info)
		}
		resolveMu.Unlock()
		if !free {
			continue
		}
		if info.AgentSessionID != ref.AgentSessionID && ref.AgentSessionID != "" {
			m.log.Info("session moved to another conversation", "id", ref.MoaID, "from", ref.AgentSessionID, "to", info.AgentSessionID)
		}
		t.Reset(5 * time.Second)
	}
}

// titleLoop names the tab after its conversation (auto title, /rename, or a
// rename from History) and keeps it current while the session runs.
func (m *Manager) titleLoop(s *Session, tp providers.TitleProvider) {
	t := time.NewTicker(4 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
		}
		ref := s.Ref()
		if ref.AgentSessionID == "" || probeHeld(s) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		title, err := tp.SessionTitle(ctx, ref)
		cancel()
		if err != nil || title == "" {
			continue
		}
		s.mu.Lock()
		changed := s.info.Name != title
		s.info.Name = title
		s.mu.Unlock()
		if changed {
			m.emitUpdated(s)
		}
	}
}

// modelLoop keeps ModelName current for agents that report it on request,
// asking again only after new output. A default from the agent's config
// never hides a model moa asked for at launch.
func (m *Manager) modelLoop(s *Session, mp providers.ModelPoller) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	var seen time.Time
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
		}
		out := s.LastOutput()
		if !seen.IsZero() && !out.After(seen) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		name, fromConv, err := mp.ModelInUse(ctx, s.Ref())
		cancel()
		if err != nil || name == "" {
			continue // server not up yet: try again next tick
		}
		seen = out
		s.mu.Lock()
		if !fromConv && s.info.Model != "" {
			s.mu.Unlock()
			continue
		}
		changed := s.info.ModelName != name
		s.info.ModelName = name
		s.mu.Unlock()
		if changed {
			m.emitUpdated(s)
		}
	}
}

// SetSessionInfo records the agent session id / transcript path.
func (m *Manager) SetSessionInfo(id string, info providers.SessionInfo) {
	s, ok := m.Get(id)
	if !ok || info.AgentSessionID == "" {
		return
	}
	s.mu.Lock()
	changed := s.info.AgentSessionID != info.AgentSessionID || (info.TranscriptPath != "" && s.ref.TranscriptPath != info.TranscriptPath)
	s.info.AgentSessionID = info.AgentSessionID
	if info.TranscriptPath != "" {
		s.ref.TranscriptPath = info.TranscriptPath
	}
	s.mu.Unlock()
	if changed {
		m.emitUpdated(s)
	}
}

// Kill stops a session (it stays listed as exited until removed).
func (m *Manager) Kill(id string) error {
	s, ok := m.Get(id)
	if !ok {
		return fmt.Errorf("session not found")
	}
	s.mu.Lock()
	proc := s.proc
	s.mu.Unlock()
	if proc != nil {
		proc.Kill()
	}
	return nil
}

// KillAll is used on daemon shutdown.
func (m *Manager) KillAll() {
	for _, s := range m.List() {
		if s.Running() {
			_ = m.Kill(s.Info().ID)
		}
	}
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
