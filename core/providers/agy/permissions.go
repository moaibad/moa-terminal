package agy

import (
	"moa/core/providers"
	"moa/proto"
)

// The ids are agy's own --mode values; "default" (no --mode) asks first.
// "auto" lets agy approve on its own, so it counts as skipping permissions.
var permissions = []proto.PermissionOption{
	{ID: "default", Name: "Ask first", Note: "Asks before edits and commands"},
	{ID: "accept-edits", Name: "Accept edits", Note: "Edits files without asking"},
	{ID: "plan", Name: "Plan", Note: "Plans first and changes nothing until you approve"},
	{ID: "auto", Name: "Auto", Note: "agy decides on its own what to run", Bypass: true},
	{ID: "bypass", Name: "Skip permissions", Note: "Approves every tool request without asking", Bypass: true},
}

func (p *Provider) Permissions() []proto.PermissionOption {
	return append([]proto.PermissionOption{}, permissions...)
}

func permissionArgs(req providers.LaunchRequest) ([]string, error) {
	opt, err := providers.PermissionFor(permissions, req.Permission, req.Profile.SkipPermissions)
	if err != nil {
		return nil, err
	}
	switch opt.ID {
	case "bypass":
		return []string{"--dangerously-skip-permissions"}, nil
	case "default":
		return nil, nil
	default:
		return []string{"--mode", opt.ID}, nil
	}
}
