package config

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"

	"moa/core/home"
	"moa/daemon/rpc"
	"moa/proto"
)

// Service gives other modules the current config and serves config.* / ui.*.
type Service struct {
	paths     home.Paths
	lookupEnv func() func(string) string
	caps      func(provider string) (proto.ProfileCapabilities, bool)
	perms     func(provider string) []proto.PermissionOption
	mu        sync.Mutex
}

// NewService wires the config domain. lookupEnv returns a fresh env lookup
// (re-read per call); caps reports what a provider supports.
func NewService(p home.Paths, lookupEnv func() func(string) string, caps func(string) (proto.ProfileCapabilities, bool)) *Service {
	return &Service{paths: p, lookupEnv: lookupEnv, caps: caps}
}

// WithPermissions adds each provider's permission modes to config.get, so
// the chat bar's mode chip needs no call to the agent.
func (s *Service) WithPermissions(perms func(provider string) []proto.PermissionOption) *Service {
	s.perms = perms
	return s
}

func (s *Service) Name() string      { return "config" }
func (s *Service) Paths() home.Paths { return s.paths }

// Current re-reads the config files.
func (s *Service) Current() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	var lookup func(string) string
	if s.lookupEnv != nil {
		lookup = s.lookupEnv()
	}
	return Load(s.paths, lookup)
}

func (s *Service) Register(r *rpc.Router) {
	r.Handle("config.get", func(ctx context.Context, c *rpc.Conn, _ json.RawMessage) (any, error) {
		return s.Snapshot(), nil
	})
	r.Handle("config.removeProject", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.ConfigRemoveProject](data)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		return nil, RemoveProject(s.paths, req.ProjectID)
	})
	r.Handle("ui.get", func(ctx context.Context, c *rpc.Conn, _ json.RawMessage) (any, error) {
		var st proto.UIState
		_ = ReadJSON(s.uiFile(), &st)
		return st, nil
	})
	r.Handle("ui.set", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		st, err := rpc.Decode[proto.UIState](data)
		if err != nil {
			return nil, err
		}
		return nil, WriteJSON(s.uiFile(), st)
	})
}

func (s *Service) uiFile() string { return filepath.Join(s.paths.State(), "ui.json") }

// Snapshot is the UI view of the config.
func (s *Service) Snapshot() proto.ConfigSnapshot {
	c := s.Current()
	out := proto.ConfigSnapshot{
		Projects: []proto.Project{},
		Profiles: []proto.Profile{},
		UI:       proto.UISettings{DefaultView: c.DefaultView},
		Terminal: proto.TerminalSettings{FontFamily: c.Terminal.FontFamily, FontSize: c.Terminal.FontSize, Scrollback: c.Terminal.Scrollback},
		Errors:   append([]string{}, c.Errors...),
		Paths:    proto.ConfigPaths{Root: s.paths.Root, Config: s.paths.Config()},
	}
	for _, p := range c.Projects {
		out.Projects = append(out.Projects, proto.Project{ID: p.ID, Name: p.Name, Path: p.Path, Dir: p.Dir, Missing: p.Missing, Scratch: p.Scratch})
	}
	for _, p := range c.Profiles {
		caps, ok := proto.ProfileCapabilities{}, true
		if s.caps != nil {
			caps, ok = s.caps(p.Provider)
		}
		if !ok {
			out.Errors = append(out.Errors, "profile "+p.ID+": unknown provider: "+p.Provider)
			continue
		}
		var perms []proto.PermissionOption
		if s.perms != nil {
			perms = s.perms(p.Provider)
		}
		out.Profiles = append(out.Profiles, proto.Profile{ID: p.ID, Name: p.Name, Provider: p.Provider, SkipPermissions: p.SkipPermissions, Capabilities: caps, Permissions: perms})
	}
	return out
}
