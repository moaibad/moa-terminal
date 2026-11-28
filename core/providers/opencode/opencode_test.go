package opencode

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"moa/core/config"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

func TestPickSession(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	ms := func(d time.Duration) int64 { return start.Add(d).UnixMilli() }
	mk := func(id, parent string, created, updated time.Duration) apiSession {
		s := apiSession{ID: id, Directory: `D:\Code\demo`, ParentID: parent}
		s.Time.Created, s.Time.Updated = ms(created), ms(updated)
		return s
	}
	ss := []apiSession{
		mk("ses_old", "", -time.Hour, 50*time.Second), // another tab's, busy since launch
		mk("ses_other", "", 20*time.Second, 40*time.Second),
		mk("ses_child", "ses_mine", 30*time.Second, 45*time.Second),
		mk("ses_mine", "", 10*time.Second, 30*time.Second),
		{ID: "ses_elsewhere", Directory: `D:\Other`},
	}
	ref := providers.SessionRef{ProjectDir: `d:\code\demo\`, Mode: proto.ModeNew, StartedAt: start, Taken: map[string]bool{"ses_other": true}}
	if id, ok := pickSession(ss, ref); !ok || id != "ses_mine" {
		t.Fatalf("new: %q %v", id, ok)
	}
	ref.Mode = proto.ModeContinue
	if _, ok := pickSession(ss, ref); !ok {
		t.Fatal("continue found nothing")
	}
	ref.Taken = map[string]bool{"ses_old": true}
	if id, ok := pickSession(ss, ref); ok {
		t.Fatalf("continue bound past a taken session: %q", id)
	}
}

func TestWithAllowAll(t *testing.T) {
	got, err := withAllowAll(`{"model":"9router/x","permission":{"bash":"ask"}}`)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	_ = json.Unmarshal([]byte(got), &cfg)
	if cfg["permission"] != "allow" || cfg["model"] != "9router/x" {
		t.Fatalf("%s", got)
	}
	if got, _ := withAllowAll(" "); got != allowAll {
		t.Fatal(got)
	}
	if _, err := withAllowAll("not json"); err == nil {
		t.Fatal("bad content accepted")
	}
}

func TestLaunchModelAndPermissions(t *testing.T) {
	p := New(providers.Deps{Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "opencode"}, nil }})
	env := launcher.NewEnv([]string{`OPENCODE_CONFIG_CONTENT={"theme":"dark"}`})
	req := providers.LaunchRequest{Profile: config.Profile{SkipPermissions: true}, Mode: proto.ModeContinue, Model: "a/b", Env: env}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(spec.Args, "--model") {
		t.Fatalf("--model passed for continue: %v", spec.Args)
	}
	var cfg map[string]any
	_ = json.Unmarshal([]byte(spec.Env.Get("OPENCODE_CONFIG_CONTENT")), &cfg)
	if cfg["permission"] != "allow" || cfg["theme"] != "dark" {
		t.Fatalf("%v", cfg)
	}
	req.Mode = proto.ModeNew
	if spec, _ := p.Launch(context.Background(), req); !slices.Contains(spec.Args, "--model") {
		t.Fatalf("--model missing for new: %v", spec.Args)
	}
}

func TestDecodeMessagesSkipsOnlyBadOnes(t *testing.T) {
	raw := []json.RawMessage{
		json.RawMessage(`{"info":{"id":"m1","role":"user"},"parts":[{"type":"text","text":"hi"}]}`),
		json.RawMessage(`"not a message"`),
		json.RawMessage(`{"info":{"id":"m2","role":"assistant","time":{"created":"soon"}},"parts":[{"type":"tool","tool":"bash","callID":"c1","state":{"status":"completed","output":{"odd":true},"input":{"command":"ls"}}},{"type":"text","text":"done"}]}`),
		json.RawMessage(`{"weird":1}`),
	}
	msgs := buildMessages(decodeMessages(raw))
	if len(msgs) != 2 || msgs[0].Blocks[0].Text != "hi" {
		t.Fatalf("%+v", msgs)
	}
	a := msgs[1]
	if len(a.Blocks) != 2 || a.Blocks[0].Tool == nil || a.Blocks[0].Tool.Title != "Running ls" || a.Blocks[1].Text != "done" {
		t.Fatalf("%+v", a)
	}
}

// After /new, a bound tab follows the session its TUI created; a resumed
// tab follows too, but never to another tab's session or an older one.
func TestNewerSessionFollowsNew(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	ms := func(d time.Duration) int64 { return start.Add(d).UnixMilli() }
	mk := func(id string, created time.Duration) apiSession {
		s := apiSession{ID: id, Directory: `D:\Code\demo`}
		s.Time.Created, s.Time.Updated = ms(created), ms(created+time.Minute)
		return s
	}
	ref := providers.SessionRef{ProjectDir: `D:\Code\demo`, Mode: proto.ModeResume, StartedAt: start, AgentSessionID: "ses_resumed"}
	ss := []apiSession{mk("ses_resumed", -time.Hour)}
	if id, ok := newerSession(ss, ref); ok {
		t.Fatalf("moved without a /new: %q", id)
	}
	ss = append(ss, mk("ses_after_new", 30*time.Second))
	if id, ok := newerSession(ss, ref); !ok || id != "ses_after_new" {
		t.Fatalf("did not follow /new: %q %v", id, ok)
	}
	ref.Taken = map[string]bool{"ses_after_new": true}
	if id, ok := newerSession(ss, ref); ok {
		t.Fatalf("moved to another tab's session: %q", id)
	}
	ref = providers.SessionRef{ProjectDir: `D:\Code\demo`, Mode: proto.ModeNew, StartedAt: start, AgentSessionID: "ses_mine"}
	ss = []apiSession{mk("ses_earlier", 5*time.Second), mk("ses_mine", 10*time.Second)}
	if id, ok := newerSession(ss, ref); ok {
		t.Fatalf("moved to an older session: %q", id)
	}
}
