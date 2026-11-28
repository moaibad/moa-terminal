package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"moa/core/home"
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// AddProject appends a folder to config.json and returns its project id.
// Adding a folder that is already listed returns the existing id. Folders
// under codeRoot are stored relative to it so the config stays portable.
func AddProject(p home.Paths, dir string) (string, error) {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", fmt.Errorf("not a folder: %s", dir)
	}
	if err := EnsureDefaults(p); err != nil {
		return "", err
	}
	var f File
	if err := readJSON(p.ConfigFile(), &f); err != nil {
		return "", fmt.Errorf("config.json: %w", err)
	}
	var dev Device
	_ = readJSON(p.DeviceFile(), &dev)

	used := map[string]bool{}
	for _, pr := range f.Projects {
		if strings.EqualFold(resolveDir(pr.Path, dev.CodeRoot), dir) {
			return pr.ID, nil
		}
		used[pr.ID] = true
	}

	name := filepath.Base(dir)
	id := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if id == "" {
		id = "project"
	}
	base := id
	for i := 2; used[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}

	path := dir
	if dev.CodeRoot != "" {
		if rel, err := filepath.Rel(dev.CodeRoot, dir); err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			path = rel
		}
	}
	f.Projects = append(f.Projects, ProjectFile{ID: id, Name: name, Path: path})
	if err := writeJSON(p.ConfigFile(), f); err != nil {
		return "", err
	}
	return id, nil
}
