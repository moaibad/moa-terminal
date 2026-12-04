package main

import (
	"log/slog"
	"time"

	"moa/core/agentkit"
	"moa/core/attachments"
	"moa/core/browser"
	"moa/core/canvas"
	"moa/core/commands"
	"moa/core/config"
	"moa/core/discord"
	"moa/core/files"
	"moa/core/git"
	"moa/core/history"
	"moa/core/home"
	"moa/core/launcher"
	"moa/core/models"
	"moa/core/ports"
	"moa/core/prompts"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/core/sessions"
	"moa/core/transcript"
	"moa/core/usage"
	"moa/daemon/rpc"
)

// agentKit is moa's agent kit: the commands moa itself gives an agent and
// the notes that go with them, rendered into the instructions every session
// is launched with and printed by `moa_daemon guide`. Adding a tool or note
// is one more entry here; removing one takes its line.
func agentKit() agentkit.Kit {
	return agentkit.New(browser.Tool(), canvas.Tool()).WithNotes(attachments.Note())
}

type wiring struct {
	sessions *sessions.Manager
	modules  []rpc.Module
}

// wire builds every module. To add a feature: one line in the modules list.
// To remove one: delete its line (the compiler shows what depended on it).
func wire(paths home.Paths, daemonExe string, dev bool, log *slog.Logger) wiring {
	var cfg *config.Service
	deps := providers.Deps{
		Paths:     paths,
		Log:       log,
		Env:       launcher.UserEnv,
		DaemonExe: daemonExe,
		Resolve: func(name string) (launcher.Command, error) {
			override := ""
			if cfg != nil {
				override = cfg.Current().Device.Binaries[name]
			}
			return launcher.Resolve(name, override, launcher.UserEnv())
		},
	}
	reg := registry.New(deps)
	cfg = config.NewService(paths, func() func(string) string { return launcher.UserEnv().Get }, reg.Capabilities).WithPermissions(reg.Permissions)
	sess := sessions.NewManager(cfg, reg, launcher.UserEnv, log).
		WithInstructions(agentKit().Instructions(daemonExe))
	prm := prompts.New(sess, log)

	return wiring{
		sessions: sess,
		modules: []rpc.Module{
			cfg,
			sess,
			history.New(cfg, reg,
				func(id string) error {
					for _, s := range sess.List() {
						if info := s.Info(); info.AgentSessionID == id {
							if err := sess.Remove(info.ID); err != nil { // kills and waits for it to exit
								return err
							}
						}
					}
					return nil
				},
				func(id string) *providers.OpenSession {
					for _, s := range sess.List() {
						if s.Running() && s.Info().AgentSessionID == id {
							return openSession(s)
						}
					}
					return nil
				},
				sess.ProbeBusy),
			usage.New(cfg, reg, sess, log),
			models.New(cfg, reg),
			transcript.New(sess, log),
			prm,
			commands.New(sess, log),
			files.New(sess, log),
			git.New(sess, log),
			attachments.New(paths, log),
			ports.New(sess),
			browser.New(func(id string) bool { _, ok := sess.Get(id); return ok }, log),
			canvas.New(paths, func(id string) (string, bool) {
				s, ok := sess.Get(id)
				if !ok {
					return "", false
				}
				return s.Info().ProjectID, true
			}, log),
			discord.New(discord.Options{Config: cfg, Sessions: sess, State: func(s *sessions.Session) discord.AgentState { return agentState(s, prm) }, Dev: dev, Log: log}),
		},
	}
}

// agentState is a tab's state for the Discord presence: waiting on the
// user beats the output signal, and a plain terminal has none.
func agentState(s *sessions.Session, prm *prompts.Module) discord.AgentState {
	if s.Info().Provider == "shell" {
		return discord.StateUnknown
	}
	if prm.Waiting(s.Info().ID) {
		return discord.StateWaiting
	}
	if openSession(s).Busy() {
		return discord.StateWorking
	}
	return discord.StateIdle
}

// openSession is a running tab as a rename sees it. Busy is output in the
// last 1.5 s (the agy/opencode "working" signal), or a turn the hooks report
// as running with output in the last 15 s (an interrupted claude turn may
// never send Stop).
func openSession(s *sessions.Session) *providers.OpenSession {
	return &providers.OpenSession{
		Ref:   s.Ref(),
		Write: s.Write,
		Busy: func() bool {
			quiet := time.Since(s.LastOutput())
			busy, known := s.Turn()
			return quiet < 1500*time.Millisecond || (known && busy && quiet < 15*time.Second)
		},
		Tail:     func() []byte { return s.Tail(16 << 10) },
		Screen:   func() ([]string, bool) { return s.Screen(48) },
		InputBox: providers.InputBoxCheck(s.Provider()),
	}
}
