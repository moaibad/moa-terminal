// Package registry lists the providers moa knows. Adding a provider = one
// folder under core/providers/<name> + one line in All().
package registry

import (
	"sort"

	"moa/core/providers"
	"moa/core/providers/agy"
	"moa/core/providers/claude"
	"moa/core/providers/opencode"
	"moa/core/providers/shell"
	"moa/proto"
)

// All constructs every provider.
func All(d providers.Deps) []providers.Provider {
	return []providers.Provider{
		claude.New(d),
		agy.New(d),
		opencode.New(d),
		shell.New(d),
	}
}

type Registry struct {
	byID map[string]providers.Provider
}

func New(d providers.Deps) *Registry {
	r := &Registry{byID: map[string]providers.Provider{}}
	for _, p := range All(d) {
		r.byID[p.ID()] = p
	}
	return r
}

func (r *Registry) Get(id string) (providers.Provider, bool) {
	p, ok := r.byID[id]
	return p, ok
}

func (r *Registry) Capabilities(id string) (proto.ProfileCapabilities, bool) {
	p, ok := r.byID[id]
	if !ok {
		return proto.ProfileCapabilities{}, false
	}
	return providers.Capabilities(p), true
}

// Permissions are the permission modes a provider offers (nil: none).
func (r *Registry) Permissions(id string) []proto.PermissionOption {
	if pl, ok := r.byID[id].(providers.PermissionLister); ok {
		return pl.Permissions()
	}
	return nil
}

func (r *Registry) IDs() []string {
	ids := make([]string, 0, len(r.byID))
	for id := range r.byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Forgetter is implemented by providers that cache per-session state.
type Forgetter interface{ Forget(moaID string) }

// Forget tells every caching provider a session is gone.
func (r *Registry) Forget(moaID string) {
	for _, p := range r.byID {
		if f, ok := p.(Forgetter); ok {
			f.Forget(moaID)
		}
	}
}
