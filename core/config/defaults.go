package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"

	"moa/core/home"
)

// DefaultFile is what a fresh install starts with: three profiles, no projects.
func DefaultFile() File {
	return File{
		Projects: []ProjectFile{},
		Profiles: []ProfileFile{
			{ID: "claude", Name: "Claude", Provider: "claude"},
			{ID: "agy", Name: "Antigravity", Provider: "agy"},
			{ID: "opencode", Name: "OpenCode", Provider: "opencode"},
		},
		UI:              UIFile{DefaultView: "chat"},
		Terminal:        TerminalFile{FontFamily: defaultFont, FontSize: defaultFontSize, Scrollback: defaultScrollback},
		RingBufferBytes: defaultRingBuffer,
	}
}

// EnsureDefaults writes config.json / device.json only when they are missing.
func EnsureDefaults(p home.Paths) error {
	if err := p.Ensure(); err != nil {
		return err
	}
	if _, err := os.Stat(p.ConfigFile()); os.IsNotExist(err) {
		if err := writeJSON(p.ConfigFile(), DefaultFile()); err != nil {
			return err
		}
	}
	if _, err := os.Stat(p.DeviceFile()); os.IsNotExist(err) {
		if err := writeJSON(p.DeviceFile(), Device{CodeRoot: guessCodeRoot(), Binaries: map[string]string{}}); err != nil {
			return err
		}
	}
	return nil
}

func guessCodeRoot() string {
	if runtime.GOOS == "windows" {
		for _, c := range []string{`D:\Code`, `C:\Code`} {
			if st, err := os.Stat(c); err == nil && st.IsDir() {
				return c
			}
		}
	}
	h, _ := os.UserHomeDir()
	if st, err := os.Stat(filepath.Join(h, "Code")); err == nil && st.IsDir() {
		return filepath.Join(h, "Code")
	}
	return h
}

// writeJSON writes atomically so a crash never leaves a half-written config.
func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// WriteJSON is exported for other state files (ui.json, usage.json).
func WriteJSON(path string, v any) error { return writeJSON(path, v) }

// ReadJSON is exported for other state files.
func ReadJSON(path string, v any) error { return readJSON(path, v) }
