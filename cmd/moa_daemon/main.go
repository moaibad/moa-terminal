// moa_daemon holds every agent session. Subcommands:
//
//	moa_daemon [serve] [--dev] [--debug]   run the daemon
//	moa_daemon hook                        forward a claude hook payload (stdin)
//	moa_daemon statusline                  forward claude statusLine JSON, print a line
//	moa_daemon browser ACTION [ARGS]       drive the tab's Browser pane (see --help)
//	moa_daemon canvas ACTION [ARGS]        make and show design canvases (see --help)
//	moa_daemon guide                       print what moa lets an agent do (its instructions)
//	moa_daemon uninstall [--yes]           remove moa: what it placed outside ~/.moa, then ~/.moa
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"moa/client"
	"moa/core/home"
	"moa/core/logging"
	"moa/daemon"
	"moa/daemon/rpc"
	"moa/version"
)

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && (args[0] == "serve" || args[0] == "hook" || args[0] == "statusline" || args[0] == "browser" || args[0] == "canvas" || args[0] == "guide" || args[0] == "uninstall") {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "hook":
		os.Exit(runIngest("hook", false))
	case "statusline":
		os.Exit(runIngest("statusline", true))
	case "browser":
		os.Exit(runBrowser(args))
	case "canvas":
		os.Exit(runCanvas(args))
	case "guide":
		os.Exit(runGuide(args))
	case "uninstall":
		os.Exit(runUninstall(args))
	default:
		os.Exit(serve(args))
	}
}

func serve(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	dev := fs.Bool("dev", false, "development mode (allows localhost origins)")
	debug := fs.Bool("debug", false, "verbose logging to stderr")
	idle := fs.Duration("idle", 60*time.Second, "exit after this long with no window and no session")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	paths := home.Resolve()
	if err := paths.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	release, lockErr := daemon.AcquireInstance(paths.State())
	if errors.Is(lockErr, daemon.ErrRunning) {
		return 0 // another daemon already serves this MOA_HOME
	}
	if release != nil {
		defer release()
	}
	// A daemon of an older build holds no lock: the ping still finds it.
	if _, ok := client.Alive(paths.DaemonFile()); ok {
		return 0
	}
	log, closer, err := logging.Open(paths.LogFile(), *debug)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer closer.Close()
	if lockErr != nil {
		log.Warn("running without the single-instance lock", "err", lockErr)
	}
	daemon.JoinKillOnCloseJob()

	exe, _ := os.Executable()
	router := rpc.NewRouter(log)
	w := wire(paths, exe, *dev, log)
	for _, m := range w.modules {
		m.Register(router)
		log.Debug("module registered", "name", m.Name())
	}
	// Folders of tabs that were open when the last daemon exited. Only safe
	// while holding the lock: otherwise another daemon's sessions own them.
	if lockErr == nil {
		w.sessions.CleanStaleState()
	}

	srv := daemon.New(daemon.Options{
		Router: router, Log: log, DaemonFile: paths.DaemonFile(), Version: version.Version,
		Dev: *dev, IdleAfter: *idle,
		Streams: func(id string) (daemon.StreamTarget, bool) {
			s, ok := w.sessions.Get(id)
			return s, ok
		},
		Busy:       func() bool { return w.sessions.RunningCount() > 0 },
		OnShutdown: w.sessions.KillAll,
	})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := srv.Run(ctx); err != nil {
		log.Error("daemon", "err", err)
		return 1
	}
	return 0
}
