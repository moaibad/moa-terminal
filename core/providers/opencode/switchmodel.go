package opencode

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"moa/core/providers"
)

// A started conversation keeps its model when the TUI is restarted with
// --model, and the API's session model switch doesn't reach the TUI either
// (see ResumeKeepsModel). Its own model dialog does. moa opens it through
// the API (POST /tui/open-models, which leaves the prompt's text alone),
// types the model's name into its search, moves the highlight onto the row
// that is exactly that model, and presses Enter only once the highlighted
// row reads as it. The search is fuzzy and doesn't rank an exact name first
// ("GPT-5.4 mini Fast" above "GPT-5.4 Fast"), and the highlighted row is
// drawn with a background only (verified with opencode 1.19.6, 2026-11-29).

const (
	dialogTitle  = "Select model"
	dialogFooter = "Connect provider"
	switchWait   = 3 * time.Second
	switchLines  = 60
	switchPoll   = 100 * time.Millisecond
	keyGap       = 60 * time.Millisecond
	currentMark  = "● "
	ellipsisMark = "…"
	keyDown      = "\x1b[B"
	keyUp        = "\x1b[A"
)

var errDialogNotOpen = errors.New("opencode's model dialog did not open: switch the model with /models in the terminal")

// SwitchModel picks model (a ListModels id, provider/model) in the TUI's
// own model dialog.
func (p *Provider) SwitchModel(ctx context.Context, t providers.Terminal, model string) error {
	ref := t.Ref()
	name, provName, err := p.modelLabel(ctx, ref, model)
	if err != nil {
		return err
	}
	if err := p.post(ctx, ref, "/tui/open-models", struct{}{}); err != nil {
		return err
	}
	if _, ok := waitDialog(ctx, t, func(dialogView) bool { return true }); !ok {
		return errDialogNotOpen
	}
	// Typed only now: before the dialog is up, the keys would go into the
	// prompt.
	if err := t.Write([]byte(name)); err != nil {
		return err
	}
	d, ok := waitDialog(ctx, t, func(d dialogView) bool { return d.search == name && len(d.rows) > 0 })
	if ok {
		d, ok = settled(ctx, t, d)
	}
	fail := func(why string) error {
		closeDialog(ctx, t)
		return fmt.Errorf("%s in opencode's model dialog: pick it there with /models", why)
	}
	if !ok {
		return fail("the search for " + model + " didn't settle")
	}
	want := d.find(name, provName)
	if want < 0 {
		return fail(model + " isn't among the matches")
	}
	at := d.highlighted()
	if at < 0 {
		return fail("couldn't tell which row is selected")
	}
	key, n := keyDown, want-at
	if n < 0 {
		key, n = keyUp, -n
	}
	for range n {
		if err := t.Write([]byte(key)); err != nil {
			return err
		}
		time.Sleep(keyGap)
	}
	if _, ok := waitDialog(ctx, t, func(d dialogView) bool {
		h := d.highlighted()
		return h >= 0 && rowIs(d.rows[h].text, name, provName)
	}); !ok {
		return fail(model + " couldn't be selected")
	}
	if err := t.Write([]byte("\r")); err != nil {
		return err
	}
	if _, ok := waitScreen(ctx, t, func(l []string) bool {
		_, open := findDialog(l)
		return !open && footerShows(l, name, provName)
	}); !ok {
		return fmt.Errorf("opencode didn't confirm the switch to %s: check its footer in the terminal", model)
	}
	return nil
}

// modelLabel is how the TUI names a model id: its display name and its
// provider's.
func (p *Provider) modelLabel(ctx context.Context, ref providers.SessionRef, model string) (name, provider string, err error) {
	provID, modelID, ok := strings.Cut(model, "/")
	if !ok || modelID == "" {
		return "", "", fmt.Errorf("not a provider/model id: %q", model)
	}
	var out struct {
		Providers []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Models map[string]struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"models"`
		} `json:"providers"`
	}
	if err := p.get(ctx, ref, "/config/providers", &out); err != nil {
		return "", "", err
	}
	for _, pr := range out.Providers {
		if pr.ID != provID {
			continue
		}
		for key, m := range pr.Models {
			if key == modelID || m.ID == modelID {
				name = m.Name
				if name == "" {
					name = modelID
				}
				return name, pr.Name, nil
			}
		}
	}
	return "", "", fmt.Errorf("opencode doesn't list %s", model)
}

// waitScreen polls the screen until ok(lines), for at most switchWait. It
// returns the last lines read either way.
func waitScreen(ctx context.Context, t providers.Terminal, ok func([]string) bool) ([]string, bool) {
	deadline := time.Now().Add(switchWait)
	var lines []string
	for {
		if l, read := t.Screen(switchLines); read {
			lines = l
			if ok(lines) {
				return lines, true
			}
		}
		if time.Now().After(deadline) {
			return lines, false
		}
		select {
		case <-ctx.Done():
			return lines, false
		case <-time.After(switchPoll):
		}
	}
}

// readDialog reads the dialog with its rows' backgrounds, measured at the
// dialog's own left column.
func readDialog(t providers.Terminal) (dialogView, bool) {
	lines, ok := t.Screen(switchLines)
	if !ok {
		return dialogView{}, false
	}
	d, open := findDialog(lines)
	if !open {
		return dialogView{}, false
	}
	lines, bgs, ok := t.ScreenBg(switchLines, d.col)
	if !ok {
		return dialogView{}, false
	}
	return parseDialog(lines, bgs)
}

// waitDialog polls until the dialog is up and ok(it), for at most
// switchWait.
func waitDialog(ctx context.Context, t providers.Terminal, ok func(dialogView) bool) (dialogView, bool) {
	deadline := time.Now().Add(switchWait)
	var d dialogView
	for {
		if v, open := readDialog(t); open {
			d = v
			if ok(d) {
				return d, true
			}
		}
		if time.Now().After(deadline) {
			return d, false
		}
		select {
		case <-ctx.Done():
			return d, false
		case <-time.After(switchPoll):
		}
	}
}

// settled waits for the matches to stop changing: results drawn while the
// search still runs could move under the highlight.
func settled(ctx context.Context, t providers.Terminal, d dialogView) (dialogView, bool) {
	deadline := time.Now().Add(switchWait)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return d, false
		case <-time.After(3 * switchPoll):
		}
		next, open := readDialog(t)
		if !open {
			return d, false
		}
		if slices.Equal(next.texts(), d.texts()) {
			return next, true
		}
		d = next
	}
	return d, false
}

// closeDialog presses Esc, but only while the dialog is still up: on the
// main screen Esc would interrupt the agent.
func closeDialog(ctx context.Context, t providers.Terminal) {
	if l, ok := t.Screen(switchLines); ok {
		if _, open := findDialog(l); open {
			_ = t.Write([]byte{0x1b})
			waitScreen(ctx, t, func(l []string) bool { _, open := findDialog(l); return !open })
		}
	}
}

// dialogView is the model dialog as drawn: the search field's text and the
// match rows, cut to the dialog's own columns (the screen behind it shows on
// both sides), with each row's background and the dialog's own.
type dialogView struct {
	col    int
	search string
	rows   []dialogRow
	bg     string
}

type dialogRow struct{ text, bg string }

func (d dialogView) texts() []string {
	out := make([]string, len(d.rows))
	for i, r := range d.rows {
		out[i] = r.text
	}
	return out
}

// find is the row that is exactly the model, or -1.
func (d dialogView) find(name, provider string) int {
	return slices.IndexFunc(d.rows, func(r dialogRow) bool { return rowIs(r.text, name, provider) })
}

// highlighted is the one row drawn with a background other than the
// dialog's, or -1 when there isn't exactly one.
func (d dialogView) highlighted() int {
	at := -1
	for i, r := range d.rows {
		if r.bg != "" && r.bg != d.bg {
			if at >= 0 {
				return -1
			}
			at = i
		}
	}
	return at
}

// findDialog reads the dialog from the screen's text: its title row holds
// "Select model" and, at its right edge, "esc"; the search field is the next
// row, then the matches down to the "Connect provider" hint.
func findDialog(lines []string) (dialogView, bool) {
	return parseDialog(lines, nil)
}

func parseDialog(lines, bgs []string) (dialogView, bool) {
	for i, l := range lines {
		r := []rune(l)
		at := runeIndex(r, dialogTitle)
		if at < 0 {
			continue
		}
		end := len(r)
		if e := runeLastIndex(r, "esc"); e > at {
			end = e + len("esc")
		}
		cut := func(j int) string {
			rr := []rune(lines[j])
			if at >= len(rr) {
				return ""
			}
			return strings.TrimSpace(string(rr[at:min(end, len(rr))]))
		}
		bg := func(j int) string {
			if j < len(bgs) {
				return bgs[j]
			}
			return ""
		}
		d := dialogView{col: at, bg: bg(i)}
		if i+1 < len(lines) {
			d.search = cut(i + 1)
		}
		for j := i + 2; j < len(lines); j++ {
			text := cut(j)
			if text == "" || strings.HasPrefix(text, dialogFooter) {
				break
			}
			d.rows = append(d.rows, dialogRow{text: text, bg: bg(j)})
		}
		return d, true
	}
	return dialogView{}, false
}

// rowIs tells whether a match row is the model: its name on the left
// (cut short with "…" when long) and its provider's name on the right.
func rowIs(row, name, provider string) bool {
	row = strings.TrimPrefix(strings.TrimSpace(row), currentMark)
	left, right := row, ""
	if i := strings.LastIndex(row, "  "); i >= 0 {
		left, right = strings.TrimSpace(row[:i]), strings.TrimSpace(row[i:])
	}
	if provider != "" && right != provider {
		return false
	}
	return sameName(left, name)
}

// footerShows tells whether the prompt's footer ("Build · <model>
// <provider>") names the model.
func footerShows(lines []string, name, provider string) bool {
	for _, l := range lines {
		_, after, ok := strings.Cut(l, "· ")
		if !ok {
			continue
		}
		after = strings.TrimSpace(after)
		if after == name || strings.HasPrefix(after, name+" ") || sameName(strings.TrimSuffix(after, " "+provider), name) {
			return true
		}
	}
	return false
}

func sameName(shown, name string) bool {
	if shown == name {
		return true
	}
	cut, ok := strings.CutSuffix(shown, ellipsisMark)
	return ok && len(cut) >= 8 && strings.HasPrefix(name, cut)
}

func runeIndex(r []rune, sub string) int {
	i := strings.Index(string(r), sub)
	if i < 0 {
		return -1
	}
	return len([]rune(string(r)[:i]))
}

func runeLastIndex(r []rune, sub string) int {
	i := strings.LastIndex(string(r), sub)
	if i < 0 {
		return -1
	}
	return len([]rune(string(r)[:i]))
}
