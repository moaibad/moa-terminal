package claude

import (
	"slices"
	"testing"

	"moa/core/config"
	"moa/core/providers"
)

func TestPermissionArgs(t *testing.T) {
	cases := []struct {
		perm string
		skip bool
		want []string
		err  bool
	}{
		{"", false, nil, false},
		{"", true, []string{"--dangerously-skip-permissions"}, false},
		{"manual", true, []string{"--permission-mode", "manual"}, false},
		{"acceptEdits", true, []string{"--permission-mode", "acceptEdits"}, false},
		{"plan", false, []string{"--permission-mode", "plan"}, false},
		{"dontAsk", false, []string{"--permission-mode", "dontAsk"}, false},
		{"auto", true, []string{"--permission-mode", "auto"}, false},
		{"auto", false, nil, true},
		{"bypassPermissions", true, []string{"--dangerously-skip-permissions"}, false},
		{"bypassPermissions", false, nil, true},
		{"default", true, nil, true},
	}
	for _, c := range cases {
		got, err := permissionArgs(providers.LaunchRequest{Permission: c.perm, Profile: config.Profile{SkipPermissions: c.skip}})
		if (err != nil) != c.err || !slices.Equal(got, c.want) {
			t.Errorf("%q skip=%v: got %v, %v", c.perm, c.skip, got, err)
		}
	}
	opts := New(providers.Deps{}).Permissions()
	if opts[0].Bypass || !opts[len(opts)-1].Bypass {
		t.Fatalf("default must be first and the skip-permissions mode last: %+v", opts)
	}
}
