package agy

import "time"

// probeIdleAfter is how long agy's output must have been silent before moa
// starts an `agy acp` of its own (a chat load, a conversation listing).
//
// Every such read spawns a short-lived agy process that shares the
// conversation store under ~/.gemini/antigravity-cli with the TUI in the
// tab. That process runs agy's startup crash recovery without checking
// whether the session's owner is still alive: it finds the pending tool
// step of the turn the TUI is running, takes it for the leftover of a
// crashed session, and rewrites it to CORTEX_STEP_STATUS_CANCELED. About a
// second later the TUI reaches that step and the turn dies with "expected
// pending tool step at index N, got status CORTEX_STEP_STATUS_CANCELED".
//
// Traced 2026-12-02 from ~/.gemini/antigravity-cli/log: moa's chat reload
// ran every 10 s while the agent streamed, and each crash followed the
// probe's "Loading/Resuming session" line by about a second. Other ACP
// hosts hit the same bug (google-antigravity/antigravity-cli#1814), and
// their fix is this one: read only while the agent is idle.
//
// 5 s is long enough that no gap inside a turn passes for idle (agy
// redraws while it works) and short enough that the chat catches up right
// after the answer. The reader also waits on a tool call still running.
const probeIdleAfter = 5 * time.Second

func (p *Provider) ProbeIdleAfter() time.Duration { return probeIdleAfter }
