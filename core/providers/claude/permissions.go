package claude

import (
	"moa/core/providers"
	"moa/proto"
)

// The ids are claude's own --permission-mode values. "auto" lets a
// classifier approve actions instead of the user, so it counts as skipping
// permissions; "dontAsk" denies whatever the user's rules don't allow, which
// asks less but allows less too, so it doesn't.
var permissions = []proto.PermissionOption{
	{ID: "manual", Name: "Ask first", Note: "Asks before edits and commands"},
	{ID: "acceptEdits", Name: "Accept edits", Note: "Edits files without asking, asks before commands"},
	{ID: "plan", Name: "Plan", Note: "Plans first and changes nothing until you approve"},
	{ID: "dontAsk", Name: "Don't ask", Note: "Never asks: denies what your permission rules don't allow"},
	{ID: "auto", Name: "Auto", Note: "A classifier approves or blocks each action, no prompts", Bypass: true},
	{ID: "bypassPermissions", Name: "Skip permissions", Note: "Runs everything without asking", Bypass: true},
}

func (p *Provider) Permissions() []proto.PermissionOption {
	return append([]proto.PermissionOption{}, permissions...)
}

// permissionArgs maps the requested mode to flags. No pick keeps the
// agent's own default (and the user's settings.json defaultMode).
func permissionArgs(req providers.LaunchRequest) ([]string, error) {
	opt, err := providers.PermissionFor(permissions, req.Permission, req.Profile.SkipPermissions)
	if err != nil {
		return nil, err
	}
	switch {
	case opt.ID == "bypassPermissions":
		return []string{"--dangerously-skip-permissions"}, nil
	case req.Permission == "":
		return nil, nil
	default:
		return []string{"--permission-mode", opt.ID}, nil
	}
}
