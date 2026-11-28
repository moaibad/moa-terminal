package agy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

// ListModels offers `agy models` with each model's effort variants
// ("gemini-4-hydrogen-high", "-low", …) folded into one model with efforts,
// the way agy's own /model screen shows them.
func (p *Provider) ListModels(ctx context.Context) ([]proto.ModelOption, error) {
	raw, err := p.rawModels(ctx)
	if err != nil {
		return nil, err
	}
	return GroupModels(raw), nil
}

// PerModelEfforts: each grouped model carries its own levels.
func (p *Provider) PerModelEfforts() bool { return true }

// Efforts is empty: agy's default model has no fixed effort list, and every
// other model lists its own.
func (p *Provider) Efforts() []string { return nil }

// rawModels runs `agy models` (id<TAB>name per line, after a "Fetching…"
// line), cached for 10 minutes. The ungrouped list is what is cached, since
// launching needs agy's own order of a model's variants.
func (p *Provider) rawModels(ctx context.Context) ([]proto.ModelOption, error) {
	return p.models.Get(10*time.Minute, func() ([]proto.ModelOption, error) {
		bin, err := p.deps.Resolve("agy")
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		home, _ := os.UserHomeDir()
		cmd := launcher.Exec(ctx, bin, []string{"models"}, p.deps.Env(), home)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("agy models: %v %s", err, strings.TrimSpace(errb.String()))
		}
		list := ParseModels(out.String())
		if len(list) == 0 {
			return nil, fmt.Errorf("unrecognized `agy models` output")
		}
		return list, nil
	})
}

// ParseModels reads `agy models` output; lines without a tab are skipped.
func ParseModels(s string) []proto.ModelOption {
	var out []proto.ModelOption
	for _, line := range strings.Split(s, "\n") {
		id, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		id, name = strings.TrimSpace(id), strings.TrimSpace(name)
		if !ok || id == "" || strings.ContainsAny(id, " ") {
			continue
		}
		if name == "" {
			name = id
		}
		out = append(out, proto.ModelOption{ID: id, Name: name})
	}
	return out
}

// splitLevel cuts an effort level off a variant id: "gemini-4-hydrogen-high"
// → ("gemini-4-hydrogen", "high").
func splitLevel(id string) (base, level string, ok bool) {
	i := strings.LastIndexByte(id, '-')
	if i <= 0 {
		return "", "", false
	}
	if !slices.Contains(providers.StandardEfforts, id[i+1:]) {
		return "", "", false
	}
	return id[:i], id[i+1:], true
}

// variantGroup is one base model and its levels in agy's listing order.
type variantGroup struct {
	base   string
	name   string // the first variant's name, level suffix removed
	levels []string
}

// variantGroups maps each base with two or more levels to its variants. A
// base that is also listed as a plain id is left alone, so the two never
// merge into one entry.
func variantGroups(raw []proto.ModelOption) map[string]*variantGroup {
	plain := map[string]bool{}
	for _, m := range raw {
		plain[m.ID] = true
	}
	groups := map[string]*variantGroup{}
	for _, m := range raw {
		base, level, ok := splitLevel(m.ID)
		if !ok || plain[base] {
			continue
		}
		g := groups[base]
		if g == nil {
			g = &variantGroup{base: base, name: stripLevelName(m.Name, level)}
			groups[base] = g
		}
		if !slices.Contains(g.levels, level) {
			g.levels = append(g.levels, level)
		}
	}
	for base, g := range groups {
		if len(g.levels) < 2 {
			delete(groups, base) // one level is no choice: keep the full id
		}
	}
	return groups
}

// stripLevelName drops a trailing "(High)" naming the level.
func stripLevelName(name, level string) string {
	open := strings.LastIndexByte(name, '(')
	if open < 0 || !strings.HasSuffix(name, ")") {
		return name
	}
	if !strings.EqualFold(strings.TrimSpace(name[open+1:len(name)-1]), level) {
		return name
	}
	if s := strings.TrimSpace(name[:open]); s != "" {
		return s
	}
	return name
}

// GroupModels folds effort variants into one option per base model, placed
// where its first variant was listed, with efforts ordered low…max.
func GroupModels(raw []proto.ModelOption) []proto.ModelOption {
	groups := variantGroups(raw)
	out := []proto.ModelOption{}
	seen := map[string]bool{}
	for _, m := range raw {
		base, _, ok := splitLevel(m.ID)
		g := groups[base]
		if !ok || g == nil {
			if !seen[m.ID] {
				seen[m.ID] = true
				out = append(out, proto.ModelOption{ID: m.ID, Name: m.Name})
			}
			continue
		}
		if seen[base] {
			continue
		}
		seen[base] = true
		efforts := []string{}
		for _, e := range providers.StandardEfforts {
			if slices.Contains(g.levels, e) {
				efforts = append(efforts, e)
			}
		}
		out = append(out, proto.ModelOption{ID: base, Name: g.name, Efforts: efforts})
	}
	return out
}

// ResolveModel turns a picked model and effort into the id agy's --model
// takes. A base model becomes one of its variants: the picked effort, else
// the first level agy lists for it. A full variant id still works; with
// another effort it switches to that variant. Models without levels take no
// effort.
func ResolveModel(raw []proto.ModelOption, model, effort string) (string, error) {
	groups := variantGroups(raw)
	if g := groups[model]; g != nil {
		if effort == "" {
			return model + "-" + g.levels[0], nil
		}
		if !slices.Contains(g.levels, effort) {
			return "", fmt.Errorf("%s has no %q effort (it takes %s)", g.name, effort, strings.Join(g.levels, ", "))
		}
		return model + "-" + effort, nil
	}
	if base, level, ok := splitLevel(model); ok {
		if g := groups[base]; g != nil && slices.Contains(g.levels, level) {
			if effort == "" || effort == level {
				return model, nil
			}
			if !slices.Contains(g.levels, effort) {
				return "", fmt.Errorf("%s has no %q effort (it takes %s)", g.name, effort, strings.Join(g.levels, ", "))
			}
			return base + "-" + effort, nil
		}
	}
	// A lone variant (gpt-oss-120b-medium) already is its only level.
	if _, level, ok := splitLevel(model); effort != "" && !(ok && level == effort) {
		return "", fmt.Errorf("model %s has no effort setting", model)
	}
	return model, nil
}

// launchModel is the --model value for a launch, and whether --effort must
// still be passed. The default model takes --effort as agy defines it; a
// failed listing passes the pick through unchanged rather than blocking the
// launch, so agy reports what it can't run.
func (p *Provider) launchModel(ctx context.Context, model, effort string) (id string, passEffort bool, err error) {
	if model == "" {
		return "", effort != "", nil
	}
	raw, err := p.rawModels(ctx)
	if err != nil {
		if p.deps.Log != nil {
			p.deps.Log.Warn("agy models failed; launching with the model as picked", "model", model, "err", err)
		}
		return model, effort != "", nil
	}
	id, err = ResolveModel(raw, model, effort)
	return id, false, err
}
