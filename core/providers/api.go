// Package providers defines what an agent CLI integration must (and may)
// implement. Concrete providers live in sub-folders; the registry package
// lists them.
package providers

import (
	"context"
	"log/slog"
	"time"

	"moa/core/config"
	"moa/core/home"
	"moa/core/launcher"
	"moa/proto"
)

// Deps is what every provider gets at construction.
type Deps struct {
	Paths home.Paths
	Log   *slog.Logger
	// Env returns a fresh clean user environment.
	Env func() launcher.Env
	// Resolve finds a binary by name, honouring device.json overrides.
	Resolve func(name string) (launcher.Command, error)
	// DaemonExe is the moa_daemon.exe path used in hook/statusline commands.
	DaemonExe string
}

// LaunchRequest describes the session to start.
type LaunchRequest struct {
	Project      config.Project
	Profile      config.Profile
	Mode         proto.SessionMode
	ResumeID     string
	MoaSessionID string
	Env          launcher.Env // clean env + MOA_* vars; provider may add more
	StateDir     string       // ~/.moa/state/sessions/<id>, already created
	Model        string       // "" = the agent's default; validated by the caller
	Effort       string       // "" = the agent's default; ignored without an effort setting
	Permission   string       // a PermissionOption.ID; "" = the profile's default; validated by the caller
	AddDirs      []string     // folders outside the project the agent may read (attachments)
	// Instructions is moa's own agent kit rendered as markdown (agentkit):
	// what moa lets this tab's agent do. "" when there is nothing to say.
	// Every provider delivers it however its CLI can; one that cannot
	// ignores it, as agy ignores AddDirs.
	Instructions string
}

// LaunchSpec is what the session manager runs: Binary + Args in Project.Dir.
type LaunchSpec struct {
	Binary         launcher.Command
	Args           []string
	Env            launcher.Env
	AgentSessionID string            // known up front (e.g. claude --session-id)
	Meta           map[string]string // provider-private (e.g. opencode port)
}

// Provider is the required part of an integration.
type Provider interface {
	ID() string
	Launch(ctx context.Context, req LaunchRequest) (LaunchSpec, error)
	// EncodeText turns chat-bar text into bytes for the PTY.
	EncodeText(text string) []byte
	// InterruptKeys is what the Stop button sends.
	InterruptKeys() []byte
}

// SessionRef is a running session as capabilities see it.
type SessionRef struct {
	MoaID          string
	ProjectDir     string
	Mode           proto.SessionMode
	AgentSessionID string
	TranscriptPath string
	Meta           map[string]string
	StartedAt      time.Time
	// ModelSetAt is when moa last switched the running session's model
	// (ModelSwitcher): only replies after it show the model in use.
	ModelSetAt time.Time
	// Taken holds the agent session ids other running tabs are bound to, so
	// a resolver never binds two tabs to one conversation. Filled by the
	// session manager's resolve loop on every attempt; nil elsewhere.
	Taken map[string]bool
}

// SessionInfo is learned after start (from hooks or by polling the agent).
type SessionInfo struct {
	AgentSessionID string
	TranscriptPath string
}

// ---- optional capabilities (checked with type assertions) ----

type HistoryProvider interface {
	ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error)
}

// HistoryDeleter permanently deletes a past conversation.
type HistoryDeleter interface {
	DeleteHistory(ctx context.Context, projectDir, id string) error
}

// TitleProvider names a running session after its conversation's title.
type TitleProvider interface {
	SessionTitle(ctx context.Context, ref SessionRef) (string, error)
}

// OpenSession is a running session on a conversation, when there is one:
// renaming goes through it (its TUI or API) instead of a second process.
type OpenSession struct {
	Ref   SessionRef
	Write func([]byte) error
	// Busy reports whether the agent is working or printed output in the
	// last moments: typed text would join its turn or a half-drawn screen.
	Busy func() bool
	// Tail returns the most recent terminal output, to see whether a menu or
	// dialog is open (Enter there would pick its default).
	Tail func() []byte
	// Screen returns the terminal's last lines as drawn now (daemon-side
	// emulator), and whether it could be read. Preferred over Tail: raw
	// output still holds dialogs that were answered and footers that were
	// redrawn.
	Screen func() ([]string, bool)
	// InputBox reports whether those screen lines show the agent's input
	// box (nil: the provider can't tell). See InputBoxReader.
	InputBox func(lines []string) bool
}

// TypingBlocked says why typing a command into the tab now is unsafe, or nil.
// Without Busy/Tail the tab's state is unknown, which also counts as unsafe.
func (o *OpenSession) TypingBlocked() error {
	if o == nil || o.Write == nil || o.Busy == nil || o.Tail == nil {
		return ErrStateUnknown
	}
	if o.Busy() {
		return ErrAgentBusy
	}
	if o.Screen != nil {
		if lines, ok := o.Screen(); ok {
			// With an input box check the box alone decides: markers misread
			// the agent's own text ("press Enter to …") above it.
			if o.InputBox != nil {
				if !o.InputBox(lines) {
					return ErrDialogOpen
				}
				return nil
			}
			if DialogOnScreen(lines) {
				return ErrDialogOpen
			}
			return nil
		}
	}
	if DialogShown(o.Tail()) {
		return ErrDialogOpen
	}
	return nil
}

// HistoryRenamer gives a conversation a new title. open is nil when no tab
// has the conversation.
type HistoryRenamer interface {
	RenameHistory(ctx context.Context, projectDir, id, title string, open *OpenSession) error
}

// UsagePoller is polled on an interval (agy /usage).
type UsagePoller interface {
	PollUsage(ctx context.Context) ([]proto.UsageWindow, error)
	PollInterval() time.Duration
}

// UsageIngester extracts usage from statusline payloads (claude).
type UsageIngester interface {
	UsageFromStatusline(payload []byte) ([]proto.UsageWindow, bool)
}

type TranscriptProvider interface {
	LoadTranscript(ctx context.Context, ref SessionRef) ([]proto.Message, error)
}

// TranscriptTiming lets expensive providers slow down chat refreshes:
// minInterval between loads, fallback reload without output, and quiet =
// how long output must be silent before reloading (0 = reload while busy).
type TranscriptTiming interface {
	TranscriptTiming() (minInterval, fallback, quiet time.Duration)
}

// IdleOnlyProbe marks a provider whose background reads start an agent
// process of their own, which must not run while the agent is working.
// agy's chat load and conversation listing each start an `agy acp`, and
// that process crash-recovers the conversation store it shares with the
// running TUI: it finds the live turn's pending tool step, takes it for an
// orphan of a crashed session, rewrites it to CORTEX_STEP_STATUS_CANCELED,
// and the turn dies a second later with "expected pending tool step at
// index N" (traced 2026-12-02; the same bug hits other ACP hosts,
// google-antigravity/antigravity-cli#1814). ProbeIdleAfter is how long the
// agent's output must have been silent before such a read may start.
type IdleOnlyProbe interface {
	ProbeIdleAfter() time.Duration
}

// ProbeHold is p's idle wait for background reads, 0 when it has none.
func ProbeHold(p any) time.Duration {
	if ip, ok := p.(IdleOnlyProbe); ok {
		return ip.ProbeIdleAfter()
	}
	return 0
}

// SessionResolver finds the agent's own session id after start when it
// could not be known up front (agy new/continue, opencode).
type SessionResolver interface {
	ResolveSession(ctx context.Context, ref SessionRef) (SessionInfo, bool, error)
}

// HookConsumer learns session info and "needs input" from hook payloads.
type HookConsumer interface {
	SessionFromHook(payload []byte) (SessionInfo, bool)
	// NeedsInputFromHook returns (needsInput, known). known=false means the
	// payload says nothing about input state.
	NeedsInputFromHook(payload []byte) (needsInput bool, known bool)
}

// HookPrompter turns hook payloads into the session's open prompts.
// ok=false means the payload is unrelated; an empty slice clears them.
type HookPrompter interface {
	PromptsFromHook(moaID string, payload []byte) (prompts []proto.Prompt, ok bool)
}

type PromptProvider interface {
	LoadPrompts(ctx context.Context, ref SessionRef) ([]proto.Prompt, error)
	// AnswerPrompt returns keystroke steps to write to the PTY, written with
	// a short pause between steps so the TUI can switch modes (e.g. "pick
	// 'Type something'" then the text then Enter). Nil when answered via API.
	AnswerPrompt(ctx context.Context, ref SessionRef, p proto.Prompt, a proto.PromptAnswer) ([][]byte, error)
}

// ModelLister offers the models (and effort levels) a session can launch
// with. Efforts is empty when the agent has no effort setting.
type ModelLister interface {
	ListModels(ctx context.Context) ([]proto.ModelOption, error)
	Efforts() []string
}

// ModelSticky is a ModelLister whose resumed conversations keep their own
// model whatever --model says.
type ModelSticky interface {
	ResumeKeepsModel() bool
}

// Terminal is a running session's terminal as a provider may drive it: its
// ref, its screen as drawn now (the last n non-blank lines; ScreenBg adds
// each line's background colour at column col, "#rrggbb" or "" for the
// default, since a highlighted list row has no text mark, and its lines hold
// one rune per terminal column), and its input.
type Terminal interface {
	Ref() SessionRef
	Screen(n int) ([]string, bool)
	ScreenBg(n, col int) ([]string, []string, bool)
	Write(b []byte) error
}

// ModelSwitcher switches a running session's model in the agent's own TUI,
// for an agent whose resumed conversation ignores --model (opencode). The
// caller holds the session's input lock and has checked that no dialog is
// open; the switcher must only press Enter on the option it verified.
type ModelSwitcher interface {
	SwitchModel(ctx context.Context, t Terminal, model string) error
}

// ModelReporter reads the model an agent says it is using from its
// statusline payload.
type ModelReporter interface {
	ModelFromStatusline(payload []byte) (string, bool)
}

// ModelPoller asks a running agent which model it uses: from the
// conversation when it has replies (fromConversation), else its default.
type ModelPoller interface {
	ModelInUse(ctx context.Context, ref SessionRef) (name string, fromConversation bool, err error)
}

// TurnReporter tells from a hook whether a turn started (busy) or ended.
type TurnReporter interface {
	TurnFromHook(payload []byte) (busy bool, known bool)
}

// PermissionLister offers the permission modes a session can start in.
type PermissionLister interface {
	Permissions() []proto.PermissionOption
}

// InputBoxReader knows what the agent's own input box looks like on its
// screen. When the box isn't there, something else has the keyboard (a
// panel such as claude's /usage, a menu) and typed text would go into it.
// Footer markers miss a panel taller than the terminal: its footer is off
// the screen, while the box is still missing.
type InputBoxReader interface {
	InputBoxShown(lines []string) bool
}

// ScreenTurnReader tells from the screen that a turn is over: a turn
// stopped with Esc ends without the hook that normally says so.
type ScreenTurnReader interface {
	TurnEndedOnScreen(lines []string) bool
}

// InputBoxCheck returns p's input box check, or nil when it has none.
func InputBoxCheck(p Provider) func([]string) bool {
	if r, ok := p.(InputBoxReader); ok {
		return r.InputBoxShown
	}
	return nil
}

// CommandLister lists the slash commands a session's agent offers.
type CommandLister interface {
	ListCommands(ctx context.Context, ref SessionRef) ([]proto.CommandOption, error)
}

// BetaTranscript marks a TranscriptProvider whose chat view is not yet
// reliable enough to be a tab's first view.
type BetaTranscript interface {
	TranscriptBeta() bool
}

// Capabilities reports which optional parts a provider implements.
func Capabilities(p Provider) proto.ProfileCapabilities {
	_, h := p.(HistoryProvider)
	_, u1 := p.(UsagePoller)
	_, u2 := p.(UsageIngester)
	_, t := p.(TranscriptProvider)
	_, pr := p.(PromptProvider)
	_, hd := p.(HistoryDeleter)
	_, hr := p.(HistoryRenamer)
	_, ml := p.(ModelLister)
	_, pl := p.(PermissionLister)
	_, cl := p.(CommandLister)
	bt, _ := p.(BetaTranscript)
	return proto.ProfileCapabilities{History: h, HistoryDelete: hd, HistoryRename: hr, Usage: u1 || u2, Transcript: t, Prompts: pr, Models: ml, Permissions: pl, Commands: cl,
		TranscriptBeta: t && bt != nil && bt.TranscriptBeta()}
}

// BracketedPaste wraps text so multi-line input arrives as one paste and is
// submitted with a single Enter (verified with claude in spike S1/S4).
func BracketedPaste(text string) []byte {
	return []byte("\x1b[200~" + text + "\x1b[201~\r")
}
