package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"moa/client"
	"moa/core/footprint"
	"moa/core/home"
	"moa/core/launcher"
)

// runUninstall removes moa: first what it placed outside its folder (the
// footprint manifest's entries, then what the installer added: a shortcut
// or the app), then the folder itself. Without --yes it only says what it
// would remove. The agents' own conversations and settings are theirs and
// stay.
func runUninstall(args []string) int {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "remove; without it the command only lists what it would remove")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: moa_daemon uninstall [--yes]\n\nRemoves moa: what it placed outside its folder, then the folder.\nWithout --yes it only lists what it would remove. Your agents'\nconversations and settings stay.")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	paths := home.Resolve()
	plan, err := uninstallPlan(paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "moa: can't read what moa placed outside its folder:", err)
		fmt.Fprintln(os.Stderr, "Nothing was removed. The record is", footprint.Open(paths).Path())
		return 1
	}
	fmt.Println("moa will remove:")
	for _, s := range plan {
		fmt.Printf("  %-26s %s\n", s.what, s.where)
	}
	fmt.Println("\nKept: your agents' own conversations and settings (claude, agy, opencode).")
	if !*yes {
		fmt.Println("Run again with --yes to remove these.")
		return 0
	}

	stopDaemon(paths)
	if n := stopMoaProcesses(paths.Bin()); n > 0 {
		fmt.Printf("Stopped %d moa process(es).\n", n)
	}
	failed := 0
	for _, s := range plan {
		if err := s.undo(); err != nil {
			failed++
			fmt.Printf("  could not remove %s: %v\n", s.what, err)
			continue
		}
		fmt.Printf("  removed %s\n", s.what)
	}
	if failed > 0 {
		fmt.Printf("\n%d step(s) failed; what is left is listed above.\n", failed)
		return 1
	}
	fmt.Println("\nmoa is uninstalled.")
	return 0
}

// step is one thing to remove and how.
type step struct {
	what, where string
	undo        func() error
}

func uninstallPlan(paths home.Paths) ([]step, error) {
	fp := footprint.Open(paths)
	entries, err := fp.List()
	if err != nil {
		return nil, err
	}
	main := isMainHome(paths)
	var plan []step
	for _, e := range entries {
		switch e.Kind {
		case footprint.KindAgyPlugin:
			// One plugin serves every moa on this machine: a dev or test
			// home leaves it while the main moa still has it.
			if !main && footprint.Open(mainHome()).Has(e.Kind, e.Name) {
				continue
			}
			plan = append(plan, step{
				what:  fmt.Sprintf("agy plugin %q", e.Name),
				where: e.Path,
				undo:  func() error { return removeAgyPlugin(e) },
			})
		default:
			// A kind this build doesn't know (written by a newer moa): its
			// path is all there is to go by.
			plan = append(plan, step{
				what:  e.Kind + " " + e.Name,
				where: e.Path,
				undo:  func() error { return removeRecorded(e.Path) },
			})
		}
	}
	// What the installer placed belongs to the main moa only.
	if main {
		for _, it := range installedItems() {
			if _, err := os.Stat(it.path); err == nil {
				p := it.path
				plan = append(plan, step{what: it.what, where: p, undo: func() error { return os.RemoveAll(p) }})
			}
		}
	}
	// The canvases are the user's own designs, not moa's bookkeeping, so
	// they are named on their own line rather than swept up inside "moa's
	// folder" — nobody should lose a month of design to a word they skimmed.
	if n := countCanvases(paths.Canvas()); n > 0 {
		plan = append(plan, step{
			what:  fmt.Sprintf("your %s", plural(n, "design canvas", "design canvases")),
			where: paths.Canvas() + "  (copy them out first if you want to keep them)",
			undo:  func() error { return nil }, // removed with the folder below
		})
	}
	root := paths.Root
	plan = append(plan, step{
		what:  "moa's folder",
		where: root + "  (config, sessions' state, attachments, logs, browser data, canvases)",
		undo:  func() error { return removeRoot(root) },
	})
	return plan, nil
}

// countCanvases counts the canvas folders, without reading what is in them.
func countCanvases(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			n++
		}
	}
	return n
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func mainHome() home.Paths {
	h, _ := os.UserHomeDir()
	return home.Paths{Root: filepath.Join(h, ".moa")}
}

func isMainHome(p home.Paths) bool {
	return strings.EqualFold(filepath.Clean(p.Root), filepath.Clean(mainHome().Root))
}

// removeAgyPlugin uses agy's own command, which also drops the plugin from
// agy's config; without agy, only the plugin's folder can go.
func removeAgyPlugin(e footprint.Entry) error {
	env := launcher.UserEnv()
	env.Set("AGY_CLI_DISABLE_AUTO_UPDATE", "true")
	if bin, err := launcher.Resolve("agy", "", env); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		h, _ := os.UserHomeDir()
		cmd := launcher.Exec(ctx, bin, []string{"plugin", "uninstall", e.Name}, env, h)
		out, err := cmd.CombinedOutput()
		if err == nil || strings.Contains(string(out), "not installed") {
			return nil
		}
	}
	return removeRecorded(e.Path)
}

// removeRecorded removes a recorded path, but only a plugin folder named as
// moa's: a damaged record must never point uninstall at anything else.
func removeRecorded(path string) error {
	if path == "" {
		return errors.New("no path recorded")
	}
	clean := filepath.Clean(path)
	if filepath.Base(filepath.Dir(clean)) != "plugins" || !strings.HasPrefix(filepath.Base(clean), "moa") {
		return fmt.Errorf("refusing to remove %s: not a moa plugin folder", path)
	}
	return os.RemoveAll(clean)
}

// stopDaemon asks a running daemon of this home to end its sessions and
// exit, and waits for it.
func stopDaemon(paths home.Paths) {
	info, ok := client.Alive(paths.DaemonFile())
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = client.Call(ctx, info, "daemon.shutdown", map[string]any{})
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if _, ok := client.Alive(paths.DaemonFile()); !ok {
			fmt.Println("Stopped the daemon and its sessions.")
			return
		}
	}
}

// installedThing is something the installer placed for the main moa.
type installedThing struct{ what, path string }
