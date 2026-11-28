// Package config loads moa's central configuration (~/.moa/config/config.json
// plus the per-device ~/.moa/device.json). It is re-read on every request so
// edits take effect without a file watcher.
package config

import "os"

// File is config.json as written by the user.
type File struct {
	Projects        []ProjectFile `json:"projects"`
	Profiles        []ProfileFile `json:"profiles"`
	UI              UIFile        `json:"ui"`
	Terminal        TerminalFile  `json:"terminal"`
	RingBufferBytes int           `json:"ringBufferBytes,omitempty"`
	// ScratchDir is where "No project" sessions run (default ~/.moa/scratch).
	ScratchDir string `json:"scratchDir,omitempty"`
}

// ScratchID is the reserved id of the built-in "No project" entry. Real
// project ids are slugs and never start with "_".
const ScratchID = "_scratch"

// HomeID is the reserved id of the user's home folder, where a plain
// terminal opened without a project starts. It is not listed with the
// projects (agents get "No project" instead).
const HomeID = "_home"

// TerminalProfileID is the built-in profile of a plain terminal (provider
// "shell"). Not listed with the agent profiles; a configured profile of the
// same id replaces it.
const TerminalProfileID = "terminal"

type ProjectFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type ProfileFile struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Provider        string            `json:"provider"`
	SkipPermissions *bool             `json:"skipPermissions,omitempty"`
	Args            []string          `json:"args,omitempty"`
	Env             map[string]string `json:"env,omitempty"`
}

type UIFile struct {
	DefaultView string `json:"defaultView,omitempty"`
}

type TerminalFile struct {
	FontFamily string `json:"fontFamily,omitempty"`
	FontSize   int    `json:"fontSize,omitempty"`
	Scrollback int    `json:"scrollback,omitempty"`
}

// Device is device.json: things that differ per machine.
type Device struct {
	CodeRoot string            `json:"codeRoot"`
	Binaries map[string]string `json:"binaries,omitempty"`
}

// Config is the resolved, validated view used by the rest of the daemon.
type Config struct {
	Projects        []Project
	Profiles        []Profile
	DefaultView     string
	Terminal        TerminalFile
	RingBufferBytes int
	Device          Device
	Errors          []string
}

type Project struct {
	ID, Name, Path string
	Dir            string
	Missing        bool
	Scratch        bool // the built-in "No project" entry
}

type Profile struct {
	ID, Name, Provider string
	SkipPermissions    bool
	Args               []string
	Env                map[string]string // already ${env:} expanded
}

func (c Config) Project(id string) (Project, bool) {
	for _, p := range c.Projects {
		if p.ID == id {
			return p, true
		}
	}
	if id == HomeID {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return Project{}, false
		}
		_, statErr := os.Stat(home)
		return Project{ID: HomeID, Name: "Home", Path: home, Dir: home, Missing: statErr != nil}, true
	}
	return Project{}, false
}

func (c Config) Profile(id string) (Profile, bool) {
	for _, p := range c.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	if id == TerminalProfileID {
		return Profile{ID: TerminalProfileID, Name: "Terminal", Provider: "shell"}, true
	}
	return Profile{}, false
}
