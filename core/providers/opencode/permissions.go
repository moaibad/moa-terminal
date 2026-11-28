package opencode

import (
	"moa/core/providers"
	"moa/proto"
)

// opencode's modes are its primary agents (--agent build|plan) plus two ways
// to stop asking: --auto approves what the user's rules don't explicitly
// deny, and "bypass" merges {"permission":"allow"} into its config (what
// skipPermissions has always done), which allows everything.
var permissions = []proto.PermissionOption{
	{ID: "build", Name: "Build", Note: "The default agent, asks as your opencode rules say"},
	{ID: "plan", Name: "Plan", Note: "The plan agent: reads and plans, doesn't edit"},
	{ID: "auto", Name: "Auto", Note: "Approves everything your rules don't explicitly deny", Bypass: true},
	{ID: "bypass", Name: "Skip permissions", Note: "Allows everything, whatever your rules say", Bypass: true},
}

func (p *Provider) Permissions() []proto.PermissionOption {
	return append([]proto.PermissionOption{}, permissions...)
}

// permissionArgs maps the requested mode to flags, and says whether
// "permission":"allow" goes into OPENCODE_CONFIG_CONTENT. No pick keeps the
// user's own default agent.
func permissionArgs(req providers.LaunchRequest) (args []string, allow bool, err error) {
	opt, err := providers.PermissionFor(permissions, req.Permission, req.Profile.SkipPermissions)
	if err != nil {
		return nil, false, err
	}
	switch {
	case opt.ID == "bypass":
		return nil, true, nil
	case opt.ID == "auto":
		return []string{"--auto"}, false, nil
	case req.Permission == "":
		return nil, false, nil
	default:
		return []string{"--agent", opt.ID}, false, nil
	}
}
