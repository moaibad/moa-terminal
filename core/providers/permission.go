package providers

import (
	"fmt"

	"moa/proto"
)

// PermissionFor picks the mode a launch runs with from a provider's options
// (default first, the skip-permissions one last). id "" is the profile's
// default: the last option when the profile skips permissions, else the
// first. An option that skips asking needs a profile with skipPermissions,
// so bypass stays a per-profile decision.
func PermissionFor(opts []proto.PermissionOption, id string, skip bool) (proto.PermissionOption, error) {
	if len(opts) == 0 {
		if id != "" {
			return proto.PermissionOption{}, fmt.Errorf("this agent has no permission modes to pick from")
		}
		return proto.PermissionOption{}, nil
	}
	if id == "" {
		if skip {
			return opts[len(opts)-1], nil
		}
		return opts[0], nil
	}
	for _, o := range opts {
		if o.ID != id {
			continue
		}
		if o.Bypass && !skip {
			return proto.PermissionOption{}, fmt.Errorf("%q runs without asking, which this profile doesn't allow (turn on skipPermissions for it in the config)", o.Name)
		}
		return o, nil
	}
	return proto.PermissionOption{}, fmt.Errorf("unknown permission mode %q", id)
}

// CheckPermission says whether a session of p may start in mode id.
func CheckPermission(p Provider, id string, skip bool) error {
	var opts []proto.PermissionOption
	if pl, ok := p.(PermissionLister); ok {
		opts = pl.Permissions()
	}
	_, err := PermissionFor(opts, id, skip)
	return err
}
