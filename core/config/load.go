package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"moa/core/home"
)

const (
	defaultRingBuffer = 2 << 20
	defaultScrollback = 10000
	defaultFontSize   = 14
	defaultFont       = "Cascadia Mono"
)

// Load reads config.json and device.json. Problems are collected in
// Config.Errors instead of failing, so the UI can show them and keep working.
// lookupEnv resolves ${env:NAME}; pass the fresh user environment.
func Load(p home.Paths, lookupEnv func(string) string) Config {
	var c Config
	if err := EnsureDefaults(p); err != nil {
		c.Errors = append(c.Errors, "creating default config: "+err.Error())
	}

	var f File
	if err := readJSON(p.ConfigFile(), &f); err != nil {
		c.Errors = append(c.Errors, "config.json: "+err.Error())
	}
	if err := readJSON(p.DeviceFile(), &c.Device); err != nil {
		c.Errors = append(c.Errors, "device.json: "+err.Error())
	}

	c.DefaultView = f.UI.DefaultView
	if c.DefaultView != "terminal" {
		c.DefaultView = "chat"
	}
	c.Terminal = f.Terminal
	if c.Terminal.FontFamily == "" {
		c.Terminal.FontFamily = defaultFont
	}
	if c.Terminal.FontSize <= 0 {
		c.Terminal.FontSize = defaultFontSize
	}
	if c.Terminal.Scrollback <= 0 {
		c.Terminal.Scrollback = defaultScrollback
	}
	c.RingBufferBytes = f.RingBufferBytes
	if c.RingBufferBytes <= 0 {
		c.RingBufferBytes = defaultRingBuffer
	}

	seen := map[string]bool{}
	for _, pf := range f.Projects {
		if pf.ID == "" || pf.ID == ScratchID || seen["p:"+pf.ID] {
			c.Errors = append(c.Errors, fmt.Sprintf("project %q: empty or duplicate id", pf.Name))
			continue
		}
		seen["p:"+pf.ID] = true
		dir := resolveDir(pf.Path, c.Device.CodeRoot)
		_, statErr := os.Stat(dir)
		name := pf.Name
		if name == "" {
			name = pf.ID
		}
		c.Projects = append(c.Projects, Project{ID: pf.ID, Name: name, Path: pf.Path, Dir: dir, Missing: statErr != nil})
	}

	// Sessions without a project still need a working folder: one fixed
	// folder keeps trust prompts to a single time and history in one place.
	scratch := strings.TrimSpace(f.ScratchDir)
	if scratch == "" {
		scratch = filepath.Join(p.Root, "scratch")
	}
	scratch = filepath.Clean(scratch)
	_ = os.MkdirAll(scratch, 0o755)
	_, scratchErr := os.Stat(scratch)
	c.Projects = append(c.Projects, Project{ID: ScratchID, Name: "No project", Path: scratch, Dir: scratch, Missing: scratchErr != nil, Scratch: true})

	for _, pf := range f.Profiles {
		if pf.ID == "" || seen["f:"+pf.ID] {
			c.Errors = append(c.Errors, fmt.Sprintf("profile %q: empty or duplicate id", pf.Name))
			continue
		}
		seen["f:"+pf.ID] = true
		skip := true
		if pf.SkipPermissions != nil {
			skip = *pf.SkipPermissions
		}
		env := map[string]string{}
		for k, v := range pf.Env {
			env[k] = ExpandEnv(v, lookupEnv)
		}
		name := pf.Name
		if name == "" {
			name = pf.ID
		}
		c.Profiles = append(c.Profiles, Profile{ID: pf.ID, Name: name, Provider: pf.Provider, SkipPermissions: skip, Args: pf.Args, Env: env})
	}
	return c
}

func resolveDir(path, codeRoot string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if filepath.IsAbs(path) || codeRoot == "" {
		return filepath.Clean(path)
	}
	return filepath.Clean(filepath.Join(codeRoot, path))
}

// readJSON decodes a file and turns syntax errors into "line N" messages.
func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}) // Notepad may add a BOM
	if err := json.Unmarshal(b, v); err != nil {
		var se *json.SyntaxError
		if errors.As(err, &se) {
			line := 1 + bytes.Count(b[:min(int(se.Offset), len(b))], []byte("\n"))
			return fmt.Errorf("line %d: %s", line, se.Error())
		}
		return err
	}
	return nil
}
