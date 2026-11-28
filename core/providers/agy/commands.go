package agy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

// staticCommands are always offered: `agy -p /help` lists only part of
// what the TUI accepts (verified 2026-11-28: no rename or clear in it).
// Written by hand, not read from the agy binary.
var staticCommands = []proto.CommandOption{
	{Name: "clear", Description: "Start a new conversation", Source: "built-in"},
	{Name: "help", Description: "Show available commands and keybindings", Source: "built-in"},
	{Name: "model", Description: "Set a model", Source: "built-in"},
	{Name: "rename", Description: "Rename the conversation", Source: "built-in"},
	{Name: "usage", Description: "View model quota usage", Source: "built-in"},
}

const (
	helpCacheFor  = 10 * time.Minute
	helpRetryFor  = time.Minute // after a failed run
	helpRunBudget = 60 * time.Second
)

// help caches `agy -p /help`; one run at a time, shared by every caller.
// Package-level because the provider is a single instance and its struct
// belongs to the launch code.
var help struct {
	mu   sync.Mutex
	at   time.Time
	ok   bool
	list []proto.CommandOption
	run  chan struct{} // closed when the running /help ends; nil when idle
}

// ListCommands returns agy's /help list merged with the static one. A
// caller whose ctx ends first gets the static list; the run continues and
// fills the cache for the next one.
func (p *Provider) ListCommands(ctx context.Context, ref providers.SessionRef) ([]proto.CommandOption, error) {
	help.mu.Lock()
	if !help.at.IsZero() && (help.ok && time.Since(help.at) < helpCacheFor || !help.ok && time.Since(help.at) < helpRetryFor) {
		list, ok := help.list, help.ok
		help.mu.Unlock()
		return mergeCommands(list), okErr(ok)
	}
	if help.run == nil {
		help.run = make(chan struct{})
		go p.runHelp(help.run)
	}
	run := help.run
	help.mu.Unlock()

	select {
	case <-run:
		help.mu.Lock()
		list, ok := help.list, help.ok
		help.mu.Unlock()
		return mergeCommands(list), okErr(ok)
	case <-ctx.Done():
		return mergeCommands(nil), ctx.Err()
	}
}

func okErr(ok bool) error {
	if ok {
		return nil
	}
	return fmt.Errorf("agy /help gave no command list")
}

func (p *Provider) runHelp(done chan struct{}) {
	list, err := p.readHelp()
	help.mu.Lock()
	help.at, help.list, help.ok, help.run = time.Now(), list, err == nil && len(list) > 0, nil
	help.mu.Unlock()
	if err != nil && p.deps.Log != nil {
		p.deps.Log.Debug("agy /help", "err", err)
	}
	close(done)
}

// readHelp runs `agy -p /help`, a built-in that calls no model. It runs in
// the user's home folder (which agy already trusts), never a project.
func (p *Provider) readHelp() ([]proto.CommandOption, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), helpRunBudget)
	defer cancel()
	home, _ := os.UserHomeDir()
	cmd := launcher.Exec(ctx, bin, []string{"-p", "/help"}, p.deps.Env(), home)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := launcher.Run(cmd); err != nil {
		return nil, fmt.Errorf("agy /help: %v %s", err, strings.TrimSpace(errb.String()))
	}
	return ParseHelp(out.String()), nil
}

// ParseHelp reads lines "/name (alias)\tdescription". Anything else (a
// header, keybindings, a line agy adds later) is skipped.
func ParseHelp(s string) []proto.CommandOption {
	var out []proto.CommandOption
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if !strings.HasPrefix(line, "/") {
			continue
		}
		head, desc, _ := strings.Cut(line, "\t")
		head = strings.TrimSpace(head)
		name, alias, _ := strings.Cut(head, " ")
		name = strings.TrimPrefix(name, "/")
		if !validName(name) {
			continue
		}
		desc = strings.TrimSpace(desc)
		if alias = strings.TrimSpace(alias); alias != "" {
			// Only "(alias)" may follow the name; anything else is not a
			// command line as moa knows them.
			a := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(alias, "("), ")"), "/")
			if !strings.HasPrefix(alias, "(") || !strings.HasSuffix(alias, ")") || !validName(a) {
				continue
			}
			if desc != "" {
				desc += " "
			}
			desc += "(also /" + a + ")"
		}
		out = append(out, proto.CommandOption{Name: name, Description: desc, Source: "built-in"})
	}
	return out
}

func validName(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == ':' || r == '.') {
			return false
		}
	}
	return true
}

// mergeCommands puts /help's entries (agy's own descriptions) before the
// static ones; the commands module drops the repeats.
func mergeCommands(parsed []proto.CommandOption) []proto.CommandOption {
	out := append([]proto.CommandOption{}, parsed...)
	return append(out, staticCommands...)
}
