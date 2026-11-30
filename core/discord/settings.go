package discord

import (
	"errors"
	"strings"

	"moa/proto"
)

// normalize fills what a missing or older discord.json leaves out.
func normalize(s proto.DiscordSettings) proto.DiscordSettings {
	switch s.Show {
	case ShowProject, ShowTitle, ShowNone, ShowCustom:
	default:
		s.Show = ShowProject
	}
	if s.HiddenProjects == nil {
		s.HiddenProjects = []string{}
	}
	if s.Buttons == nil {
		s.Buttons = []proto.DiscordButton{}
	}
	if s.ModelIn != InStatus {
		s.ModelIn = ""
	}
	if s.HarnessIn != InStatus && s.HarnessIn != Hidden {
		s.HarnessIn = ""
	}
	s.DetailsText = clip(s.DetailsText, maxText)
	if _, ok := assetKeys[s.Provider]; !ok && s.Provider != ProviderNone {
		s.Provider = ""
	}
	s.ModelName = clip(s.ModelName, maxText)
	s.HarnessName = clip(s.HarnessName, maxText)
	switch s.Sessions {
	case SessionsFixed:
		s.SessionCount = min(max(s.SessionCount, 1), maxSessions)
	case SessionsHidden:
	default:
		s.Sessions = ""
	}
	s.ElapsedOffset = min(max(s.ElapsedOffset, 0), maxOffset)
	return s
}

// validate checks settings sent from the UI. A button with neither a label
// nor a link is an unused slot and is dropped.
func validate(s proto.DiscordSettings) (proto.DiscordSettings, error) {
	switch s.Show {
	case ShowProject, ShowTitle, ShowNone, ShowCustom:
	default:
		return s, errors.New("show must be project, title, custom or none")
	}
	if s.ModelIn != "" && s.ModelIn != InStatus {
		return s, errors.New(`the model goes in the tooltip ("") or the status line ("status")`)
	}
	switch s.HarnessIn {
	case "", InStatus, Hidden:
	default:
		return s, errors.New(`the harness goes in the tooltip (""), the status line ("status") or nowhere ("hidden")`)
	}
	if _, ok := assetKeys[s.Provider]; !ok && s.Provider != "" && s.Provider != ProviderNone {
		return s, errors.New("unknown harness: " + s.Provider)
	}
	switch s.Sessions {
	case "", SessionsHidden:
	case SessionsFixed:
		if s.SessionCount < 1 || s.SessionCount > maxSessions {
			return s, errors.New("the number of sessions must be 1 to 999")
		}
	default:
		return s, errors.New("sessions must be real (\"\"), fixed or hidden")
	}
	if s.ElapsedOffset < 0 || s.ElapsedOffset > maxOffset {
		return s, errors.New("the timer can start at most 999 hours in")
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
