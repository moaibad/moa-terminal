package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"moa/client"
	"moa/core/browser"
	"moa/core/home"
	"moa/proto"
)

// Agents read this to learn the command, so it says what each action does
// and what comes back, not just the syntax.
const browserUsage = `moa_daemon browser: drive this tab's Browser pane in moa's window.

Usage: moa_daemon browser [--session ID] ACTION [ARGS]

Actions:
  open URL           load a URL, a host (example.com) or a path on the tab's
                     dev server (/settings)
  snapshot           print the page's title, address, text and its controls,
                     each with a number to use as REF
  click REF          click a control: its number from snapshot, or a CSS selector
  fill REF TEXT      put TEXT into a field (REF as for click); the words after
                     REF are joined, so quoting TEXT is optional
  screenshot [FILE]  save a PNG of the page to FILE, or to moa's attachments
                     folder, and print the file's path (open it to look)
  back, forward      move through the pane's history
  reload             reload the page

The session is $MOA_SESSION_ID, set in every moa tab; --session ID overrides it.
moa's window must be open: the Browser pane lives there. Run snapshot before
click or fill to get the numbers.
`

type browserArgs struct {
	help    bool
	session string
	action  string
	args    []string // as sent to the daemon
	file    string   // screenshot's FILE, which stays local
}

func parseBrowserArgs(argv []string, getenv func(string) string) (browserArgs, error) {
	var a browserArgs
	i := 0
flags:
	for ; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "--":
			i++
			break flags
		case arg == "-h" || arg == "--help" || arg == "-help":
			a.help = true
			return a, nil
		case arg == "--session" || arg == "-session":
			if i+1 >= len(argv) {
				return a, errors.New("--session needs an ID")
			}
			i++
			a.session = argv[i]
		case strings.HasPrefix(arg, "--session="):
			a.session = strings.TrimPrefix(arg, "--session=")
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			return a, fmt.Errorf("unknown flag %s", arg)
		default:
			break flags
		}
	}
	if i >= len(argv) || argv[i] == "help" {
		a.help = true
		return a, nil
	}
	a.action, a.args = argv[i], append([]string(nil), argv[i+1:]...)

	switch a.action {
	case "open":
		if len(a.args) == 1 {
			a.args[0] = undoMSYSPath(a.args[0], getenv, cygpathToUnix)
		}
	case "fill":
		// Agents often leave TEXT unquoted; everything after REF is the text.
		if len(a.args) > 2 {
			a.args = []string{a.args[0], strings.Join(a.args[1:], " ")}
		}
	case "screenshot":
		if len(a.args) > 1 {
			return a, errors.New("screenshot takes at most one FILE")
		}
		if len(a.args) == 1 {
			a.file, a.args = a.args[0], nil
		}
	}
	if err := browser.Validate(a.action, a.args); err != nil {
		return a, err
	}
	if a.session == "" {
		a.session = getenv("MOA_SESSION_ID")
	}
	if a.session == "" {
		return a, errors.New("no session: run it inside a moa tab ($MOA_SESSION_ID) or pass --session ID")
	}
	return a, nil
}

func runBrowser(argv []string) int {
	a, err := parseBrowserArgs(argv, os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "moa_daemon browser: %v\nRun `moa_daemon browser --help` for usage.\n", err)
		return 1
	}
	if a.help {
		fmt.Print(browserUsage)
		return 0
	}
	if err := browserAct(a, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "moa_daemon browser %s: %v\n", a.action, err)
		return 1
	}
	return 0
}

func browserAct(a browserArgs, out io.Writer) error {
	paths := home.Resolve()
	info, err := client.Discover(paths.DaemonFile())
	if err != nil {
		return errors.New("moa isn't running (no daemon found): open moa's window")
	}
	// A little past the daemon's own wait, so its clearer error arrives first.
	ctx, cancel := context.WithTimeout(context.Background(), browser.DefaultTimeout+10*time.Second)
	defer cancel()
	data, err := client.Call(ctx, info, "browser.act", proto.BrowserAct{SessionID: a.session, Action: a.action, Args: a.args})
	if err != nil {
		return err
	}
	var rep proto.BrowserActReply
	if len(data) > 0 {
		if err := json.Unmarshal(data, &rep); err != nil {
			return fmt.Errorf("bad reply from moa: %w", err)
		}
	}
	if rep.Text != "" {
		fmt.Fprintln(out, strings.TrimRight(rep.Text, "\n"))
	}
	if a.action != "screenshot" {
		return nil
	}
	p, err := saveScreenshot(rep.Data, a.file, paths.Attachments(), time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintln(out, p)
	return nil
}

// saveScreenshot writes the PNG to file, or — when the agent named none — to
// moa's attachments folder, which is moa's own data (never the project) and
// is already readable by the agents and cleaned up over time.
func saveScreenshot(b64, file, attachmentsDir string, now time.Time) (string, error) {
	if b64 == "" {
		return "", errors.New("moa's window sent no image")
	}
	if i := strings.Index(b64, "base64,"); i >= 0 && strings.HasPrefix(b64, "data:") {
		b64 = b64[i+len("base64,"):]
	}
	png, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("bad image from moa's window: %w", err)
	}
	if file == "" {
		if err := os.MkdirAll(attachmentsDir, 0o755); err != nil {
			return "", err
		}
		file = filepath.Join(attachmentsDir, screenshotName(now))
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, png, 0o644); err != nil {
		return "", err
	}
	return abs, nil
}

// screenshotName carries milliseconds so two shots in one second don't
// overwrite each other.
func screenshotName(t time.Time) string {
	return fmt.Sprintf("screenshot-%s-%03d.png", t.Format("20060102-150405"), t.Nanosecond()/int(time.Millisecond))
}
