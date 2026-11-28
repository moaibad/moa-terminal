package opencode

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

func allowKey(t *testing.T, dir string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := json.Marshal(filepath.Join(real, "*"))
	return string(k)
}

func TestWithExternalDirs(t *testing.T) {
	dir := t.TempDir()
	key := allowKey(t, dir)
	cases := []struct{ name, in, want string }{
		{"absent", ``, `{"permission":{"external_directory":{` + key + `:"allow"}}}`},
		{"no permission", `{"model":"9router/x"}`, `{"model":"9router/x","permission":{"external_directory":{` + key + `:"allow"}}}`},
		{"null", `{"permission":null}`, `{"permission":{"external_directory":{` + key + `:"allow"}}}`},
		// A string is opencode's shorthand for {"*": action}.
		{"string", `{"permission":"allow"}`, `{"permission":{"*":"allow","external_directory":{` + key + `:"allow"}}}`},
		{"object, ext string", `{"permission":{"external_directory":"deny","*":"ask","bash":"allow"}}`,
			`{"permission":{"*":"ask","bash":"allow","external_directory":{"*":"deny",` + key + `:"allow"}}}`},
		{"object, ext rules kept in order", `{"permission":{"external_directory":{"~/z/*":"allow","*":"deny",` + key + `:"deny"},"edit":"ask"}}`,
			`{"permission":{"edit":"ask","external_directory":{"~/z/*":"allow","*":"deny",` + key + `:"allow"}}}`},
	}
	for _, c := range cases {
		got, err := withExternalDirs(c.in, []string{dir})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if !json.Valid([]byte(got)) {
			t.Errorf("%s: invalid JSON %s", c.name, got)
		}
	}
	for _, bad := range []string{`not json`, `[1]`, `{"permission":5}`, `{"permission":{"external_directory":[]}}`, `{"a":1} {}`} {
		if _, err := withExternalDirs(bad, []string{dir}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	// A missing folder adds nothing and leaves the content untouched.
	if got, err := withExternalDirs(`{"x":1}`, []string{filepath.Join(dir, "missing")}); err != nil || got != `{"x":1}` {
		t.Fatalf("missing dir: %q %v", got, err)
	}
}

func TestLaunchAllowsAddDirs(t *testing.T) {
	dir := t.TempDir()
	p := New(providers.Deps{Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "opencode"}, nil }})
	env := launcher.NewEnv([]string{`OPENCODE_CONFIG_CONTENT={"theme":"dark"}`})
	req := providers.LaunchRequest{Mode: proto.ModeNew, Env: env, AddDirs: []string{dir}}
	req.Profile.SkipPermissions = true
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"permission":{"*":"allow","external_directory":{` + allowKey(t, dir) + `:"allow"}},"theme":"dark"}`
	if got := spec.Env.Get("OPENCODE_CONFIG_CONTENT"); got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}
