package agy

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
		{"default", true, nil, false},
		{"accept-edits", true, []string{"--mode", "accept-edits"}, false},
		{"plan", false, []string{"--mode", "plan"}, false},
		{"auto", true, []string{"--mode", "auto"}, false},
		{"auto", false, nil, true},
		{"bypass", true, []string{"--dangerously-skip-permissions"}, false},
		{"bypass", false, nil, true},
		{"acceptEdits", true, nil, true},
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
