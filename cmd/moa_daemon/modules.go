package main

import (
	"log/slog"

	"moa/core/config"
	"moa/core/history"
	"moa/core/home"
	"moa/core/launcher"
	"moa/core/prompts"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/core/sessions"
	"moa/core/transcript"
	"moa/core/usage"
	"moa/daemon/rpc"
	"moa/proto"
)

type wiring struct {
	sessions *sessions.Manager
	modules  []rpc.Module
}

// wire builds every module. To add a feature: one line in the modules list.
// To remove one: delete its line (the compiler shows what depended on it).
func wire(paths home.Paths, daemonExe string, log *slog.Logger) wiring {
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
	cfg = config.NewService(paths, func() func(string) string { return launcher.UserEnv().Get }, reg.Capabilities)
	sess := sessions.NewManager(cfg, reg, launcher.UserEnv, log)

	return wiring{
		sessions: sess,
		modules: []rpc.Module{
			cfg,
			sess,
			history.New(cfg, reg, func(id string) bool {
				for _, s := range sess.List() {
					if info := s.Info(); info.State == proto.StateRunning && info.AgentSessionID == id {
						return true
					}
				}
				return false
			}),
			usage.New(cfg, reg, sess, log),
			transcript.New(sess, log),
			prompts.New(sess, log),
		},
	}
}
