package discord

import (
	"errors"
	"strings"

	"moa/proto"
)

// normalize fills what a missing or older discord.json leaves out.
func normalize(s proto.DiscordSettings) proto.DiscordSettings {
	switch s.Show {
	case ShowProject, ShowTitle, ShowNone:
	default:
		s.Show = ShowProject
	}
	if s.HiddenProjects == nil {
		s.HiddenProjects = []string{}
	}
	if s.Buttons == nil {
		s.Buttons = []proto.DiscordButton{}
	}
	return s
}

// validate checks settings sent from the UI. A button with neither a label
// nor a link is an unused slot and is dropped.
func validate(s proto.DiscordSettings) (proto.DiscordSettings, error) {
	switch s.Show {
	case ShowProject, ShowTitle, ShowNone:
	default:
		return s, errors.New("show must be project, title or none")
	}
	var kept []proto.DiscordButton
	for _, b := range s.Buttons {
		b.Label, b.URL = strings.TrimSpace(b.Label), strings.TrimSpace(b.URL)
		if b.Label == "" && b.URL == "" {
			continue
		}
		if b.Label == "" {
			return s, errors.New("a button needs a label")
		}
		if !ValidURL(b.URL) {
			return s, errors.New("a button's link must start with https:// or http://")
		}
		kept = append(kept, b)
	}
	if len(kept) > maxButtons {
		return s, errors.New("Discord shows at most two buttons")
	}
	s.Buttons = kept
	return normalize(s), nil
}
