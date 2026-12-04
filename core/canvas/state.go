package canvas

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// State is what moa remembers about canvases that the folders cannot say:
// which canvas a project last worked in. It is bookkeeping, not work, so it
// lives in ~/.moa/state and a canvas folder stays a plain folder of HTML.
// Losing this file costs a convenience and no design.
type State struct {
	path string

	mu       sync.Mutex
	Projects map[string]string `json:"projects"`
}

// OpenState reads the file if it is there. A missing or damaged one starts
// empty rather than failing: it only remembers a preference.
func OpenState(stateDir string) *State {
	s := &State{path: filepath.Join(stateDir, "canvas.json"), Projects: map[string]string{}}
	b, err := os.ReadFile(s.path)
	if err != nil {
		return s
	}
	var on struct {
		Projects map[string]string `json:"projects"`
	}
	if json.Unmarshal(b, &on) == nil && on.Projects != nil {
		s.Projects = on.Projects
	}
	return s
}

// CanvasFor is the canvas a project last used, or "".
func (s *State) CanvasFor(project string) string {
	if s == nil || project == "" {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Projects[project]
}

// Remember ties a project to a canvas. It is what makes `canvas new` able to
// say "this project already has one" instead of quietly making a second.
func (s *State) Remember(project, canvas string) {
	if s == nil || project == "" || canvas == "" {
		return
	}
	s.mu.Lock()
	if s.Projects[project] == canvas {
		s.mu.Unlock()
		return
	}
	s.Projects[project] = canvas
	b := s.encode()
	s.mu.Unlock()
	s.write(b)
}

// encode marshals under the caller's lock. write does the disk part without
// it, so a slow filesystem never holds a reader up.
func (s *State) encode() []byte {
	b, err := json.MarshalIndent(struct {
		Projects map[string]string `json:"projects"`
	}{s.Projects}, "", "  ")
	if err != nil {
		return nil
	}
	return b
}

// write replaces the file atomically, so a reader never sees half of it.
func (s *State) write(b []byte) {
	if len(b) == 0 {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, s.path)
	}
}

// Forget drops a canvas nothing points at any more, so a project whose canvas
// was deleted by hand is not refused a new one forever.
func (s *State) Forget(canvas string) {
	if s == nil || canvas == "" {
		return
	}
	s.mu.Lock()
	changed := false
	for p, c := range s.Projects {
		if c == canvas {
			delete(s.Projects, p)
			changed = true
		}
	}
	var b []byte
	if changed {
		b = s.encode()
	}
	s.mu.Unlock()
	s.write(b)
}

// Project is the project a canvas belongs to, or "": the reverse lookup a
// listing shows.
func (s *State) Project(canvas string) string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for p, c := range s.Projects {
		if c == canvas {
			return p
		}
	}
	return ""
}
