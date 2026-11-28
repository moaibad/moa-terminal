package opencode

import (
	"context"
	"encoding/json"

	"moa/core/providers"
	"moa/proto"
)

// tuiCommands are commands of opencode's TUI itself, which its API's
// /command does not list. Written by hand, not read from the binary.
var tuiCommands = []proto.CommandOption{
	{Name: "compact", Description: "Summarize the session"},
	{Name: "editor", Description: "Write the message in an external editor"},
	{Name: "export", Description: "Export the conversation"},
	{Name: "help", Description: "Show help"},
	{Name: "init", Description: "Create or update AGENTS.md"},
	{Name: "models", Description: "Choose the model"},
	{Name: "new", Description: "Start a new session"},
	{Name: "sessions", Description: "Switch to another session"},
	{Name: "share", Description: "Share the session"},
	{Name: "themes", Description: "Choose the theme"},
}

// apiCommand is one entry of GET /command (opencode's "Command" schema:
// name, description?, agent?, model?, source? = command|mcp|skill,
// template, subtask?, hints). Only what the menu shows is read.
type apiCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
}

// ListCommands asks the open tab's TUI server for its commands and adds the
// TUI's own. Without the server (port not known yet, or it failed) the TUI
// commands are returned with the error.
func (p *Provider) ListCommands(ctx context.Context, ref providers.SessionRef) ([]proto.CommandOption, error) {
	builtin := map[string]bool{}
	tui := make([]proto.CommandOption, len(tuiCommands))
	for i, c := range tuiCommands {
		c.Source = "built-in"
		tui[i] = c
		builtin[c.Name] = true
	}
	var raw []json.RawMessage
	if err := p.get(ctx, ref, "/command", &raw); err != nil {
		return tui, err
	}
	out := decodeCommands(raw, builtin)
	return append(out, tui...), nil
}

// decodeCommands reads entries one by one: one of an unknown shape is
// skipped alone. opencode's own init/review come back as source "command"
// like the user's, so known names are marked built-in.
func decodeCommands(raw []json.RawMessage, builtin map[string]bool) []proto.CommandOption {
	out := make([]proto.CommandOption, 0, len(raw))
	for _, r := range raw {
		var c apiCommand
		if err := json.Unmarshal(r, &c); err != nil {
			if _, typeErr := err.(*json.UnmarshalTypeError); !typeErr {
				continue
			}
		}
		if c.Name == "" {
			continue
		}
		src := "custom"
		switch {
		case builtin[c.Name] || c.Name == "review":
			src = "built-in"
		case c.Source == "mcp" || c.Source == "skill":
			src = c.Source
		}
		out = append(out, proto.CommandOption{Name: c.Name, Description: oneLineDesc(c.Description), Source: src})
	}
	return out
}

func oneLineDesc(s string) string {
	b := []rune(s)
	for i, r := range b {
		if r == '\n' || r == '\r' {
			b = b[:i]
			break
		}
	}
	if len(b) > 160 {
		b = append(b[:159], '…')
	}
	return string(b)
}
