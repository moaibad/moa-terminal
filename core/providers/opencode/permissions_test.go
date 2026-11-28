package opencode

import (
	"context"
	"slices"
	"testing"

	"moa/core/config"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

func TestPermissionArgs(t *testing.T) {
	cases := []struct {
		perm  string
		skip  bool
		want  []string
		allow bool
		err   bool
	}{
		{"", false, nil, false, false},
		{"", true, nil, true, false},
		{"build", true, []string{"--agent", "build"}, false, false},
		{"plan", false, []string{"--agent", "plan"}, false, false},
		{"auto", true, []string{"--auto"}, false, false},
		{"auto", false, nil, false, true},
		{"bypass", true, nil, true, false},
		{"bypass", false, nil, false, true},
		{"manual", true, nil, false, true},
	}
	for _, c := range cases {
		got, allow, err := permissionArgs(providers.LaunchRequest{Permission: c.perm, Profile: config.Profile{SkipPermissions: c.skip}})
		if (err != nil) != c.err || !slices.Equal(got, c.want) || allow != c.allow {
			t.Errorf("%q skip=%v: got %v allow=%v, %v", c.perm, c.skip, got, allow, err)
		}
	}
	opts := New(providers.Deps{}).Permissions()
	if opts[0].Bypass || !opts[len(opts)-1].Bypass {
		t.Fatalf("default must be first and the skip-permissions mode last: %+v", opts)
	}
}

// A non-bypass pick on a skip-permissions profile leaves the allow-all
// config out, on resume too.
func TestLaunchPlanOnSkipProfile(t *testing.T) {
	p := New(providers.Deps{Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "opencode"}, nil }})
	req := providers.LaunchRequest{Profile: config.Profile{SkipPermissions: true}, Mode: proto.ModeResume, ResumeID: "ses_1", Permission: "plan", Env: launcher.NewEnv(nil)}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.Index(spec.Args, "--agent"); i < 0 || spec.Args[i+1] != "plan" {
		t.Fatalf("args: %v", spec.Args)
	}
	if v := spec.Env.Get("OPENCODE_CONFIG_CONTENT"); v != "" {
		t.Fatalf("allow-all config passed: %s", v)
	}
}
