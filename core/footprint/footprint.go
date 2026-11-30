// Package footprint records what moa places outside its own folder
// (~/.moa, or MOA_HOME), so `moa_daemon uninstall` can take each thing away
// and nothing is left behind. Whatever moa puts elsewhere is recorded here
// the moment it is placed; docs/system/agents.md lists every kind.
package footprint

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"moa/core/home"
)

// KindAgyPlugin is the plugin moa installs into agy (`agy plugin install`),
// whose rule points agy at `moa_daemon guide`. Undone with `agy plugin
// uninstall <Name>`.
const KindAgyPlugin = "agy-plugin"

// Entry is one thing moa placed outside its folder.
type Entry struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Path  string `json:"path,omitempty"`  // where it lives, for the record and as a last resort
	Added string `json:"added,omitempty"` // RFC 3339
}

// Manifest is the record, a JSON file in moa's state folder.
type Manifest struct {
	path string
	mu   sync.Mutex
}

// Open returns the manifest of paths' moa folder. Nothing is read or
// written until it is used.
func Open(paths home.Paths) *Manifest {
	return &Manifest{path: filepath.Join(paths.State(), "footprint.json")}
}

// Path is the manifest's file.
func (m *Manifest) Path() string { return m.path }

// List returns the entries, none when nothing was ever recorded.
func (m *Manifest) List() ([]Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.read()
}

// Record adds e, or refreshes the entry of the same kind and name.
func (m *Manifest) Record(e Entry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	list, err := m.read()
	if err != nil {
		return err
	}
	if e.Added == "" {
		e.Added = time.Now().UTC().Format(time.RFC3339)
	}
	if i := slices.IndexFunc(list, func(x Entry) bool { return x.Kind == e.Kind && x.Name == e.Name }); i >= 0 {
		e.Added = list[i].Added
		list[i] = e
	} else {
		list = append(list, e)
	}
	return m.write(list)
}

// Has reports whether an entry of that kind and name is recorded.
func (m *Manifest) Has(kind, name string) bool {
	list, err := m.List()
	return err == nil && slices.ContainsFunc(list, func(x Entry) bool { return x.Kind == kind && x.Name == name })
}

// Forget drops the entry of that kind and name, once it is undone.
func (m *Manifest) Forget(kind, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	list, err := m.read()
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(list, func(x Entry) bool { return x.Kind == kind && x.Name == name })
	return m.write(kept)
}

func (m *Manifest) read() ([]Entry, error) {
	b, err := os.ReadFile(m.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out.Entries, nil
}

// write replaces the file whole, through a temporary file, so a crash never
// leaves half a record: a lost entry would be a thing left behind.
func (m *Manifest) write(list []Entry) error {
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(struct {
		Entries []Entry `json:"entries"`
	}{list}, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.path)
}
