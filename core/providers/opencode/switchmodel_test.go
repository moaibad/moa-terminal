package opencode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"moa/core/providers"
)

// Screens as opencode 1.19.6 drew them (120 columns), with the prompt and
// toast behind the dialog showing on both sides.
var (
	screenMain = []string{
		`                       ┃  Ask anything… "Fix a TODO in the codebase"`,
		`                       ┃  Build · thirty/deepseek-v4.1-flash 9router`,
		`                                                                       tab agents  ctrl+p commands`,
	}
	screenDialog = []string{
		`                                  Select model                                     esc`,
		`                                  Search`,
		`                                  thirty/claude-opus-5`,
		`                       ┃  Buil  ● thirty/deepseek-v4.1-flash`,
		`                       ╹▀▀▀▀▀▀    thirty/glm-5.1                                          ▀▀▀▀▀▀▀▀`,
		`                                  Connect provider ctrl+a  Favorite ctrl+f`,
	}
	screenSearched = []string{
		`                                  Select model                                     esc`,
		`                                  thirty/glm-5.3-flash-mod`,
		`                                  thirty/glm-5.3-flash-mod                     9router`,
		`                                  thirty/thirty/glm-5.3-flash-mod              9router`,
		`                       ┃          Connect provider ctrl+a  Favorite ctrl+f`,
	}
	screenSwitched = []string{
		`                       ┃  Ask anything… "Fix a TODO in the codebase"`,
		`                       ┃  Build · thirty/glm-5.3-flash-mod 9router`,
	}
)

// Over a conversation the dialog's blank rows aren't blank screen lines: the
// scrollbar and the text behind show beside them (154 columns, seen in a
// real tab, 2026-11-29). "▣" is wide: ScreenBg gives its second column as a
// space.
var screenOverConversation = []string{
	`     ▣   Build · thirty/thirty/qwen3.8-flash · 5    Select model                                     esc      █`,
	`                                                                                                              █`,
	`                                                    thirty/deepseek-v4.1-flash-1017                           █`,
	`                                                                                                              █`,
	`                                                    thirty/deepseek-v4.1-flash-1017              9router      █`,
	`                                                    thirty/thirty/deepseek-v4.1-flash-1017       9router      █`,
	`                                                                                                              █`,
	`                                                    Connect provider ctrl+a  Favorite ctrl+f                  █`,
	`     the conversation goes on below the dialog                                                               █`,
}

func TestFindDialogOverAConversation(t *testing.T) {
	bgs := []string{dialogBg, dialogBg, dialogBg, dialogBg, hlBg, dialogBg, dialogBg, dialogBg, ""}
	d, ok := parseDialog(screenOverConversation, bgs)
	if !ok || d.search != "thirty/deepseek-v4.1-flash-1017" || len(d.rows) != 2 {
		t.Fatalf("dialog %+v %v", d, ok)
	}
	if d.find("thirty/deepseek-v4.1-flash-1017", "9router") != 0 || d.highlighted() != 0 {
		t.Fatalf("find %d highlighted %d", d.find("thirty/deepseek-v4.1-flash-1017", "9router"), d.highlighted())
	}
	// Cut off before its footer: the rows can't be told from the screen
	// behind, so none are taken.
	d, _ = parseDialog(screenOverConversation[:6], bgs[:6])
	if len(d.rows) != 0 {
		t.Fatalf("rows without a footer: %+v", d.rows)
	}
}

func TestFindDialog(t *testing.T) {
	if _, ok := findDialog(screenMain); ok {
		t.Fatal("dialog found on the main screen")
	}
	d, ok := findDialog(screenDialog)
	if !ok || d.search != "Search" || len(d.rows) == 0 || d.rows[0].text != "thirty/claude-opus-5" {
		t.Fatalf("dialog %+v %v", d, ok)
	}
	d, _ = findDialog(screenSearched)
	if d.search != "thirty/glm-5.3-flash-mod" || len(d.rows) != 2 || d.find("thirty/glm-5.3-flash-mod", "9router") != 0 {
		t.Fatalf("searched %+v", d)
	}
}

func TestRowIs(t *testing.T) {
	cases := []struct {
		row, name, prov string
		want            bool
	}{
		{"thirty/glm-5.3-flash-mod                     9router", "thirty/glm-5.3-flash-mod", "9router", true},
		{"thirty/thirty/glm-5.3-flash-mod              9router", "thirty/glm-5.3-flash-mod", "9router", false},
		{"thirty/glm-5.3-flash-mod                     OpenRouter", "thirty/glm-5.3-flash-mod", "9router", false},
		{"● GPT-5.4 Fast                               OpenAI", "GPT-5.4 Fast", "OpenAI", true},
		{"GPT-5.4                                      OpenAI", "GPT-5.4 Fast", "OpenAI", false},
		{"Nemotron 3 Ultra 550B A55B Reaso…            OpenRouter", "Nemotron 3 Ultra 550B A55B Reasoning", "OpenRouter", true},
		{"thirty/glm-5.3-flash-mod", "thirty/glm-5.3-flash-mod", "9router", false}, // no provider: can't tell
	}
	for _, c := range cases {
		if got := rowIs(c.row, c.name, c.prov); got != c.want {
			t.Errorf("rowIs(%q, %q, %q) = %v", c.row, c.name, c.prov, got)
		}
	}
}

func TestFooterShows(t *testing.T) {
	if footerShows(screenMain, "thirty/glm-5.3-flash", "9router") {
		t.Fatal("old model read as the new one")
	}
	if !footerShows(screenSwitched, "thirty/glm-5.3-flash-mod", "9router") {
		t.Fatal("switched footer not read")
	}
	if footerShows(screenSwitched, "thirty/glm-5.3-flash", "9router") {
		t.Fatal("a longer name read as a shorter one")
	}
	// Over a conversation: a reply's header names a model without its
	// provider, and the footer has the folder at its right.
	conv := []string{
		`     ▣  Build · thirty/deepseek-v4.1-flash-1017 · 5.2s                                                       █`,
		`   ┃  Build · thirty/thirty/qwen3.8-flash 9router                                          /D:\Code\moa:main`,
	}
	if footerShows(conv, "thirty/deepseek-v4.1-flash-1017", "9router") {
		t.Fatal("a reply's header read as the footer")
	}
	if !footerShows(conv, "thirty/thirty/qwen3.8-flash", "9router") {
		t.Fatal("footer with the folder at its right not read")
	}
}

// fakeTUI is opencode's TUI as SwitchModel sees it: the API opens the
// dialog, typed text searches, arrows move the highlight (a background
// only), Enter picks the highlighted match.
type fakeTUI struct {
	mu      sync.Mutex
	opened  bool
	search  string
	hl      int
	picked  string
	writes  []string
	matches []string // what a search shows
	frozen  bool     // arrows do nothing
	ref     providers.SessionRef
}

const (
	dialogBg = "#1e2030"
	hlBg     = "#8aadf4"
)

func (f *fakeTUI) Ref() providers.SessionRef { return f.ref }

func (f *fakeTUI) render() ([]string, []string) {
	if !f.opened {
		if f.picked != "" {
			return []string{"  Build · " + f.picked + " 9router"}, []string{""}
		}
		return screenMain, make([]string, len(screenMain))
	}
	lines := []string{"    Select model                         esc", "    " + f.search}
	bgs := []string{dialogBg, dialogBg}
	if f.search != "Search" {
		for i, m := range f.matches {
			lines = append(lines, "    "+m)
			if i == f.hl {
				bgs = append(bgs, hlBg)
			} else {
				bgs = append(bgs, dialogBg)
			}
		}
	}
	return append(lines, "    Connect provider ctrl+a  Favorite ctrl+f"), append(bgs, dialogBg)
}

func (f *fakeTUI) Screen(int) ([]string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, _ := f.render()
	return l, true
}

func (f *fakeTUI) ScreenBg(int, int) ([]string, []string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, b := f.render()
	return l, b, true
}

func (f *fakeTUI) Write(b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := string(b)
	f.writes = append(f.writes, s)
	switch {
	case !f.opened:
		// Typed into the prompt: the bug the dialog check prevents.
	case s == "\r":
		f.opened = false
		f.picked = strings.TrimSpace(strings.Split(f.matches[f.hl], "  ")[0])
	case s == "\x1b":
		f.opened = false
	case s == keyDown:
		if !f.frozen && f.hl < len(f.matches)-1 {
			f.hl++
		}
	case s == keyUp:
		if !f.frozen && f.hl > 0 {
			f.hl--
		}
	default:
		f.search, f.hl = s, 0
	}
	return nil
}

func fakeServer(t *testing.T, tui *fakeTUI) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/config/providers":
			_, _ = w.Write([]byte(`{"providers":[{"id":"ninerouter","name":"9router","models":{"thirty/glm-5.3-flash-mod":{"id":"thirty/glm-5.3-flash-mod","name":"thirty/glm-5.3-flash-mod"}}}]}`))
		case "/tui/open-models":
			tui.mu.Lock()
			tui.opened, tui.search = true, "Search"
			tui.mu.Unlock()
			_, _ = w.Write([]byte("true"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	tui.ref = providers.SessionRef{Meta: map[string]string{"port": u.Port()}}
}

const (
	rowWanted = "thirty/glm-5.3-flash-mod       9router"
	rowOther  = "thirty/thirty/glm-5.3-flash-mod       9router"
)

func TestSwitchModelPicksTheFirstMatch(t *testing.T) {
	tui := &fakeTUI{matches: []string{rowWanted, rowOther}}
	fakeServer(t, tui)
	if err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/thirty/glm-5.3-flash-mod"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tui.writes, "|"); got != "thirty/glm-5.3-flash-mod|\r" {
		t.Fatalf("writes %q", got)
	}
}

// The fuzzy search ranks another model first: the highlight is moved down
// to the exact one before Enter.
func TestSwitchModelMovesToTheExactMatch(t *testing.T) {
	tui := &fakeTUI{matches: []string{rowOther, "thirty/glm-5.3       9router", rowWanted}}
	fakeServer(t, tui)
	if err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/thirty/glm-5.3-flash-mod"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tui.writes, "|"); got != "thirty/glm-5.3-flash-mod|"+keyDown+"|"+keyDown+"|\r" {
		t.Fatalf("writes %q", got)
	}
	if tui.picked != "thirty/glm-5.3-flash-mod" {
		t.Fatalf("picked %q", tui.picked)
	}
}

// When the highlight doesn't land on the model, Enter is never pressed.
func TestSwitchModelNeverPicksAnotherMatch(t *testing.T) {
	tui := &fakeTUI{matches: []string{rowOther, rowWanted}, frozen: true}
	fakeServer(t, tui)
	err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/thirty/glm-5.3-flash-mod")
	if err == nil || !strings.Contains(err.Error(), "/models") {
		t.Fatalf("err %v", err)
	}
	if got := strings.Join(tui.writes, "|"); got != "thirty/glm-5.3-flash-mod|"+keyDown+"|\x1b" {
		t.Fatalf("writes %q", got)
	}
	if tui.picked != "" {
		t.Fatalf("picked %q", tui.picked)
	}
}

func TestSwitchModelNotAmongTheMatches(t *testing.T) {
	tui := &fakeTUI{matches: []string{rowOther}}
	fakeServer(t, tui)
	err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/thirty/glm-5.3-flash-mod")
	if err == nil || !strings.Contains(err.Error(), "isn't among") {
		t.Fatalf("err %v", err)
	}
	if got := strings.Join(tui.writes, "|"); got != "thirty/glm-5.3-flash-mod|\x1b" {
		t.Fatalf("writes %q", got)
	}
}

func TestSwitchModelTypesNothingWithoutTheDialog(t *testing.T) {
	tui := &fakeTUI{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config/providers" {
			_, _ = w.Write([]byte(`{"providers":[{"id":"ninerouter","name":"9router","models":{"m":{"id":"m","name":"m"}}}]}`))
			return
		}
		_, _ = w.Write([]byte("true")) // "opened", but nothing shows
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	tui.ref = providers.SessionRef{Meta: map[string]string{"port": u.Port()}}
	err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/m")
	if !errors.Is(err, errDialogNotOpen) {
		t.Fatalf("err %v", err)
	}
	if len(tui.writes) != 0 {
		t.Fatalf("typed %q into the prompt", tui.writes)
	}
}

func TestSwitchModelUnknownModel(t *testing.T) {
	tui := &fakeTUI{}
	fakeServer(t, tui)
	if err := New(providers.Deps{}).SwitchModel(context.Background(), tui, "ninerouter/nope"); err == nil {
		t.Fatal("unknown model accepted")
	}
	if len(tui.writes) != 0 {
		t.Fatalf("typed %q", tui.writes)
	}
}
