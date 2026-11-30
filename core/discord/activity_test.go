package discord

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"moa/proto"
)

var t0 = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

func sample() []Tab {
	return []Tab{
		{ID: "a", ProjectID: "p1", Project: "moa-terminal", Name: "Discord presence", Provider: "claude", Model: "Opus 5.5", Started: t0.Add(10 * time.Minute), LastOutput: t0.Add(time.Hour), State: StateIdle},
		{ID: "b", ProjectID: "p2", Project: "work-api", Name: "Fix login", Provider: "opencode", Model: "deepseek", Started: t0, LastOutput: t0.Add(2 * time.Hour), State: StateWorking},
		{ID: "c", ProjectID: "p1", Project: "moa-terminal", Provider: "shell", Started: t0.Add(time.Minute), LastOutput: t0.Add(30 * time.Minute)},
	}
}

func settings(mod func(*proto.DiscordSettings)) proto.DiscordSettings {
	s := normalize(proto.DiscordSettings{Enabled: true})
	if mod != nil {
		mod(&s)
	}
	return s
}

func TestBuildNothingRunning(t *testing.T) {
	if p := Build(nil, "", settings(nil)); p != nil {
		t.Fatalf("Build(no tabs) = %+v, want nil", p)
	}
}

func TestBuildFollowsFocus(t *testing.T) {
	p := Build(sample(), "a", settings(nil))
	if p.Details != "Working on moa-terminal" {
		t.Fatalf("details = %q", p.Details)
	}
	if p.Provider != "claude" || p.SmallText != "Claude Code · Opus 5.5" {
		t.Fatalf("small = %q %q", p.Provider, p.SmallText)
	}
	// The state is the busiest tab's, the timer the oldest tab's.
	if p.State != "Working · 3 sessions" {
		t.Fatalf("state = %q", p.State)
	}
	if p.Start != t0.Unix() {
		t.Fatalf("start = %d, want %d", p.Start, t0.Unix())
	}
}

func TestBuildWithoutFocusTakesLastOutput(t *testing.T) {
	for _, focus := range []string{"", "gone"} {
		p := Build(sample(), focus, settings(nil))
		if p.Details != "Working on work-api" || p.Provider != "opencode" {
			t.Fatalf("focus %q: %+v", focus, p)
		}
	}
}

func TestBuildPrivacy(t *testing.T) {
	cases := []struct {
		name  string
		focus string
		mod   func(*proto.DiscordSettings)
		want  string
	}{
		{"title", "a", func(s *proto.DiscordSettings) { s.Show = ShowTitle }, "Discord presence"},
		{"title unknown falls back to project", "c", func(s *proto.DiscordSettings) { s.Show = ShowTitle }, "Working on moa-terminal"},
		{"none", "a", func(s *proto.DiscordSettings) { s.Show = ShowNone }, "Using moa"},
		{"hidden project", "b", func(s *proto.DiscordSettings) { s.HiddenProjects = []string{"p2"} }, "Using moa"},
		{"hidden project, title too", "b", func(s *proto.DiscordSettings) { s.Show = ShowTitle; s.HiddenProjects = []string{"p2"} }, "Using moa"},
	}
	for _, c := range cases {
		p := Build(sample(), c.focus, settings(c.mod))
		if p.Details != c.want {
			t.Errorf("%s: details = %q, want %q", c.name, p.Details, c.want)
		}
		if strings.Contains(p.State, "work-api") || strings.Contains(p.SmallText, "work-api") {
			t.Errorf("%s: project name leaked: %+v", c.name, p)
		}
	}
}

func TestBuildHideModelAndState(t *testing.T) {
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.HideModel, s.HideState = true, true }))
	if p.SmallText != "Claude Code" || p.State != "3 sessions" {
		t.Fatalf("%+v", p)
	}
}

func TestBuildStates(t *testing.T) {
	tabs := sample()
	tabs[0].State = StateWaiting
	if p := Build(tabs, "", settings(nil)); p.State != "Waiting for you · 3 sessions" {
		t.Fatalf("state = %q", p.State)
	}
	// A lone terminal has no agent state to show.
	if p := Build(sample()[2:], "", settings(nil)); p.State != "1 session" || p.Provider != "shell" || p.SmallText != "Terminal" {
		t.Fatalf("%+v", p)
	}
}

func TestBuildButtons(t *testing.T) {
	p := Build(sample(), "", settings(func(s *proto.DiscordSettings) {
		s.Buttons = []proto.DiscordButton{
			{Label: "GitHub", URL: "https://github.com/moaibad"},
			{Label: "no link", URL: "ftp://x"},
			{Label: strings.Repeat("x", 40), URL: "https://example.com"},
			{Label: "third", URL: "https://example.org"},
		}
	}))
	if len(p.Buttons) != 2 || p.Buttons[0].Label != "GitHub" || utf8.RuneCountInString(p.Buttons[1].Label) != maxButtonLabel {
		t.Fatalf("buttons = %+v", p.Buttons)
	}
}

func TestBuildFitsDiscordLimits(t *testing.T) {
	tabs := sample()[:1]
	tabs[0].Project = strings.Repeat("é", 300)
	tabs[0].Model = strings.Repeat("m", 300)
	p := Build(tabs, "", settings(nil))
	for _, s := range []string{p.Details, p.State, p.SmallText} {
		if n := utf8.RuneCountInString(s); n > maxText || n < 2 {
			t.Fatalf("%d characters: %q", n, s)
		}
	}
	tabs[0].Project, tabs[0].Name = "x", "y"
	if p := Build(tabs, "", settings(func(s *proto.DiscordSettings) { s.Show = ShowTitle })); p.Details != "Working on x" {
		t.Fatalf("details = %q", p.Details)
	}
}

func TestToActivity(t *testing.T) {
	if toActivity(nil) != nil {
		t.Fatal("a nil preview must clear the presence")
	}
	a := toActivity(Build(sample(), "c", settings(nil)))
	if a.Assets.LargeImage != "moa" || a.Assets.SmallImage != "terminal" || a.Timestamps == nil || a.Type != 0 {
		t.Fatalf("%+v", a)
	}
}

func TestBuildModelInStatus(t *testing.T) {
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.ModelIn = ModelInStatus }))
	if p.State != "Working · Opus 5.5 · 3 sessions" || p.SmallText != "Claude Code" {
		t.Fatalf("%+v", p)
	}
	// Hidden wins over where it would go.
	p = Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.ModelIn, s.HideModel = ModelInStatus, true }))
	if strings.Contains(p.State, "Opus") || strings.Contains(p.SmallText, "Opus") {
		t.Fatalf("%+v", p)
	}
}

func TestBuildSessionCount(t *testing.T) {
	cases := []struct {
		mod  func(*proto.DiscordSettings)
		want string
	}{
		{func(s *proto.DiscordSettings) { s.Sessions, s.SessionCount = SessionsFixed, 12 }, "Working · 12 sessions"},
		{func(s *proto.DiscordSettings) { s.Sessions, s.SessionCount = SessionsFixed, 1 }, "Working · 1 session"},
		{func(s *proto.DiscordSettings) { s.Sessions = SessionsHidden }, "Working"},
	}
	for _, c := range cases {
		if p := Build(sample(), "a", settings(c.mod)); p.State != c.want {
			t.Errorf("state = %q, want %q", p.State, c.want)
		}
	}
	// Nothing left to say: no state line at all, not an empty one.
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.Sessions, s.HideState = SessionsHidden, true }))
	if p.State != "" {
		t.Fatalf("state = %q", p.State)
	}
}

func TestBuildElapsedOffset(t *testing.T) {
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.ElapsedOffset = 3*60 + 15 }))
	if want := t0.Add(-(3*time.Hour + 15*time.Minute)).Unix(); p.Start != want {
		t.Fatalf("start = %d, want %d", p.Start, want)
	}
}

func TestBuildHarnessAndModelOverrides(t *testing.T) {
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) {
		s.HarnessIn, s.ModelIn, s.Provider, s.ModelName = InStatus, InStatus, "opencode", "GPT-9"
	}))
	if p.State != "Working · OpenCode · GPT-9 · 3 sessions" || p.Provider != "opencode" || p.SmallText != "OpenCode" {
		t.Fatalf("%+v", p)
	}
	p = Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.HarnessName = "My Agent" }))
	if p.SmallText != "My Agent · Opus 5.5" || p.Provider != "claude" {
		t.Fatalf("a renamed harness keeps its logo: %+v", p)
	}
	// No logo: nothing to hover, but the line can still name the harness.
	p = Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.Provider, s.HarnessIn = ProviderNone, InStatus }))
	if p.Provider != "" || p.SmallText != "" || p.State != "Working · Claude Code · 3 sessions" {
		t.Fatalf("%+v", p)
	}
}

func TestBuildIdle(t *testing.T) {
	if p := BuildIdle(t0, settings(nil)); p != nil {
		t.Fatalf("idle presence without asking: %+v", p)
	}
	on := func(s *proto.DiscordSettings) { s.ShowIdle = true }
	if p := BuildIdle(time.Time{}, settings(on)); p != nil {
		t.Fatalf("idle presence with no window: %+v", p)
	}
	p := BuildIdle(t0, settings(on))
	if p.Details != "Using moa" || p.State != "Idle" || p.Start != t0.Unix() || p.Provider != "" {
		t.Fatalf("%+v", p)
	}
	p = BuildIdle(t0, settings(func(s *proto.DiscordSettings) {
		on(s)
		s.Provider, s.ModelName, s.ModelIn, s.Sessions, s.SessionCount, s.ElapsedOffset = "claude", "Opus 5.5", InStatus, SessionsFixed, 4, 60
	}))
	if p.State != "Idle · Opus 5.5 · 4 sessions" || p.Provider != "claude" || p.SmallText != "Claude Code" || p.Start != t0.Add(-time.Hour).Unix() {
		t.Fatalf("%+v", p)
	}
}

func TestBuildHiddenHarness(t *testing.T) {
	p := Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.HarnessIn = Hidden }))
	if p.Provider != "claude" || p.SmallText != "Opus 5.5" || strings.Contains(p.State, "Claude") {
		t.Fatalf("the logo stays, its tooltip only the model: %+v", p)
	}
	p = Build(sample(), "a", settings(func(s *proto.DiscordSettings) { s.HarnessIn, s.HideModel = Hidden, true }))
	if p.Provider != "claude" || p.SmallText != "" {
		t.Fatalf("nothing to name: %+v", p)
	}
}

func TestBuildCustomFirstLine(t *testing.T) {
	custom := func(text string) func(*proto.DiscordSettings) {
		return func(s *proto.DiscordSettings) {
			s.Show, s.DetailsText, s.HiddenProjects = ShowCustom, text, []string{"p1"}
		}
	}
	if p := Build(sample(), "a", settings(custom("Building something big"))); p.Details != "Building something big" {
		t.Fatalf("details = %q", p.Details)
	}
	if p := Build(sample(), "a", settings(custom(" "))); p.Details != "Using moa" {
		t.Fatalf("an empty custom line: %q", p.Details)
	}
	idle := custom("Thinking")
	p := BuildIdle(t0, settings(func(s *proto.DiscordSettings) { idle(s); s.ShowIdle = true }))
	if p.Details != "Thinking" {
		t.Fatalf("idle details = %q", p.Details)
	}
}
