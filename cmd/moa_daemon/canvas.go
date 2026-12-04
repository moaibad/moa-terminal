package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"moa/client"
	"moa/core/canvas"
	"moa/core/home"
	"moa/proto"
)

type canvasArgs struct {
	help     bool
	session  string
	action   string
	title    string   // new: the words after the flags, joined
	canvas   string   // new --canvas NAME, show NAME, where NAME
	page     string   // show PAGE
	asPage   bool     // new --page
	separate bool     // new --separate
	args     []string // as sent to the daemon, for show
}

// parseCanvasArgs reads the command line by hand rather than with a FlagSet,
// for the same reason `browser` does: the action comes before its words and
// agents leave a title unquoted, so everything after the flags is the title.
func parseCanvasArgs(argv []string, getenv func(string) string) (canvasArgs, error) {
	var a canvasArgs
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
	a.action = argv[i]
	rest := argv[i+1:]

	// The action's own flags may sit anywhere among its words.
	var words []string
	for j := 0; j < len(rest); j++ {
		switch arg := rest[j]; {
		case arg == "--page" || arg == "-page":
			a.asPage = true
		case arg == "--separate" || arg == "-separate":
			a.separate = true
		case arg == "--canvas" || arg == "-canvas":
			if j+1 >= len(rest) {
				return a, errors.New("--canvas needs a name")
			}
			j++
			a.canvas = rest[j]
		case strings.HasPrefix(arg, "--canvas="):
			a.canvas = strings.TrimPrefix(arg, "--canvas=")
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			return a, fmt.Errorf("unknown flag %s", arg)
		default:
			words = append(words, arg)
		}
	}

	switch a.action {
	case "list":
		if len(words) > 0 {
			return a, errors.New("list takes no arguments")
		}
	case "new":
		a.title = strings.Join(words, " ")
		if strings.TrimSpace(a.title) == "" {
			return a, errors.New("new needs a TITLE")
		}
	case "show":
		if len(words) > 0 {
			a.canvas = words[0]
		}
		if len(words) > 1 {
			a.page = words[1]
		}
		if len(words) > 2 {
			return a, errors.New("show takes a canvas and a page at most")
		}
		a.args = []string{a.canvas, a.page}
	case "where":
		if len(words) > 0 {
			a.canvas = words[0]
		}
		if len(words) > 1 {
			return a, errors.New("where takes one canvas at most")
		}
	default:
		return a, fmt.Errorf("unknown canvas action %q (known: list, new, show, where)", a.action)
	}
	if a.session == "" {
		a.session = getenv("MOA_SESSION_ID")
	}
	return a, nil
}

func runCanvas(argv []string) int {
	a, err := parseCanvasArgs(argv, os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "moa_daemon canvas: %v\nRun `moa_daemon canvas --help` for usage.\n", err)
		return 1
	}
	if a.help {
		fmt.Println(canvas.Tool().Help())
		return 0
	}
	if err := canvasDo(a, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "moa_daemon canvas %s: %v\n", a.action, err)
		return 1
	}
	return 0
}

func canvasDo(a canvasArgs, out io.Writer) error {
	paths := home.Resolve()
	info, err := client.Discover(paths.DaemonFile())
	if err != nil {
		return errors.New("moa isn't running (no daemon found): open moa's window")
	}
	// A little past the daemon's own wait, so its clearer error arrives first.
	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout+10*time.Second)
	defer cancel()

	switch a.action {
	case "list", "where":
		return canvasShowFolder(ctx, info, a, out)
	case "new":
		return canvasNew(ctx, info, a, out)
	case "show":
		data, err := client.Call(ctx, info, proto.MethodCanvasAct, proto.CanvasAct{
			SessionID: a.session, Action: "show", Args: a.args,
		})
		if err != nil {
			return err
		}
		var rep proto.CanvasActReply
		if len(data) > 0 {
			_ = json.Unmarshal(data, &rep)
		}
		if rep.Text != "" {
			fmt.Fprintln(out, strings.TrimRight(rep.Text, "\n"))
		}
		return nil
	}
	return fmt.Errorf("unknown canvas action %q", a.action)
}

func canvasNew(ctx context.Context, info proto.DaemonInfo, a canvasArgs, out io.Writer) error {
	data, err := client.Call(ctx, info, proto.MethodCanvasNew, proto.CanvasNew{
		SessionID: a.session, Canvas: a.canvas, Title: a.title, Page: a.asPage, Separate: a.separate,
	})
	if err != nil {
		return err
	}
	var made proto.CanvasMade
	if err := json.Unmarshal(data, &made); err != nil {
		return fmt.Errorf("bad reply from moa: %w", err)
	}
	what := "canvas " + made.Canvas
	if a.asPage {
		what = "page " + made.Page + " in " + made.Canvas
	}
	fmt.Fprintf(out, "Made %s.\nWrite each design option as its own HTML file in:\n  %s\n", what, made.Dir)
	fmt.Fprintf(out, "Name them a-…, b-…, c-… to order them. Give each a <title> and a\n<meta name=\"moa-frame\" content=\"WxH\">, and link ../tokens.css.\n")
	return nil
}

func canvasShowFolder(ctx context.Context, info proto.DaemonInfo, a canvasArgs, out io.Writer) error {
	if a.action == "where" && a.canvas != "" {
		data, err := client.Call(ctx, info, proto.MethodCanvasRead, proto.CanvasRead{Name: a.canvas})
		if err != nil {
			return err
		}
		var doc proto.CanvasDoc
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("bad reply from moa: %w", err)
		}
		fmt.Fprintf(out, "%s — %s\n", doc.Name, doc.Title)
		for _, p := range doc.Pages {
			fmt.Fprintf(out, "\n  %s (%s)\n", p.Title, p.Name)
			for _, f := range p.Frames {
				fmt.Fprintf(out, "    %-28s %4d×%-4d %s\n", f.Name, f.W, f.H, f.URL)
			}
			if len(p.Frames) == 0 {
				fmt.Fprintln(out, "    (no frames yet)")
			}
		}
		return nil
	}
	data, err := client.Call(ctx, info, proto.MethodCanvasList, proto.CanvasInfo{})
	if err != nil {
		return err
	}
	var listing proto.CanvasListing
	if err := json.Unmarshal(data, &listing); err != nil {
		return fmt.Errorf("bad reply from moa: %w", err)
	}
	fmt.Fprintf(out, "Canvases live in %s\n", listing.Root)
	if len(listing.Canvases) == 0 {
		fmt.Fprintln(out, "\nThere are none yet. Make one with `moa_daemon canvas new TITLE`.")
		return nil
	}
	fmt.Fprintln(out)
	for _, c := range listing.Canvases {
		line := fmt.Sprintf("  %-28s %-24s %d page(s), %d frame(s)", c.Name, c.Title, c.Pages, c.Frames)
		if c.Project != "" {
			line += "  · " + c.Project
		}
		fmt.Fprintln(out, line)
	}
	return nil
}
