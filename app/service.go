// Package app is the thin Wails layer: it makes sure the daemon is running
// and hands the UI the address/token. Everything else happens in the daemon.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"moa/client"
	"moa/core/config"
	"moa/core/home"
	"moa/version"
)

type Service struct {
	paths home.Paths
	dev   bool
	log   *slog.Logger
}

func NewService(paths home.Paths, dev bool, log *slog.Logger) *Service {
	return &Service{paths: paths, dev: dev, log: log}
}

// DaemonConn is what the UI needs to open its WebSockets.
type DaemonConn struct {
	URL     string `json:"url"`
	Token   string `json:"token"`
	Version string `json:"version"`
}

type AppInfo struct {
	Version string `json:"version"`
	Dev     bool   `json:"dev"`
	Home    string `json:"home"`
}

func (s *Service) Info() AppInfo {
	return AppInfo{Version: version.Version, Dev: s.dev, Home: s.paths.Root}
}

// EnsureDaemon returns a live daemon, starting one if needed.
func (s *Service) EnsureDaemon() (DaemonConn, error) {
	if info, ok := client.Alive(s.paths.DaemonFile()); ok {
		return conn(info.Port, info.Token, info.Version), nil
	}
	exe, err := s.daemonPath()
	if err != nil {
		return DaemonConn{}, err
	}
	args := []string{"serve"}
	if s.dev {
		args = append(args, "--dev")
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), "MOA_HOME="+s.paths.Root)
	if err := startDetached(cmd); err != nil {
		return DaemonConn{}, fmt.Errorf("start daemon: %w", err)
	}
	_ = cmd.Process.Release()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		if info, ok := client.Alive(s.paths.DaemonFile()); ok {
			return conn(info.Port, info.Token, info.Version), nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return DaemonConn{}, errors.New("daemon did not respond; see " + s.paths.LogFile())
}

// AddProject asks for a folder and adds it to config.json. It returns the
// project id, or "" when the user cancels the picker.
func (s *Service) AddProject() (string, error) {
	dir, err := application.Get().Dialog.OpenFile().
		SetTitle("Add project").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	// Closing the picker is no error: Wails reports it as one ("cancelled
	// by user", from an internal package moa can't import), which the
	// sidebar showed in red.
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "cancelled by user") {
		return "", nil
	}
	if err != nil || dir == "" {
		return "", err
	}
	return config.AddProject(s.paths, dir)
}

// OpenProjectFolder shows a project's folder in Explorer. It takes a project
// id, not a path, so the window can only open folders the config lists.
func (s *Service) OpenProjectFolder(projectID string) error {
	p, ok := config.Load(s.paths, nil).Project(projectID)
	if !ok {
		return fmt.Errorf("project %q is not in the config", projectID)
	}
	if p.Missing {
		return fmt.Errorf("folder not found: %s", p.Dir)
	}
	// Start, not Run: explorer.exe exits 1 even when it opened the folder.
	return exec.Command("explorer.exe", p.Dir).Start()
}

// OpenConfigFolder shows ~/.moa/config in Explorer.
func (s *Service) OpenConfigFolder() error {
	_ = os.MkdirAll(s.paths.Config(), 0o755)
	return exec.Command("explorer.exe", s.paths.Config()).Start()
}

func (s *Service) daemonPath() (string, error) {
	if p := os.Getenv("MOA_DAEMON_PATH"); p != "" {
		return p, nil
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	p := filepath.Join(filepath.Dir(self), "moa_daemon.exe")
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("moa_daemon.exe not found in %s", filepath.Dir(self))
	}
	return p, nil
}

func conn(port int, token, ver string) DaemonConn {
	return DaemonConn{URL: "ws://127.0.0.1:" + strconv.Itoa(port), Token: token, Version: ver}
}
