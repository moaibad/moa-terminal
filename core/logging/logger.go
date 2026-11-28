// Package logging sets up the daemon's file logger.
package logging

import (
	"io"
	"log/slog"
	"os"
)

// maxLogBytes caps the log so a long-running daemon never fills the disk;
// truncating on start is enough for a personal tool.
const maxLogBytes = 5 << 20

// Open returns a logger writing to path (and stderr when debug is set).
func Open(path string, debug bool) (*slog.Logger, io.Closer, error) {
	if st, err := os.Stat(path); err == nil && st.Size() > maxLogBytes {
		_ = os.Truncate(path, 0)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, err
	}
	var w io.Writer = f
	level := slog.LevelInfo
	if debug {
		w = io.MultiWriter(f, os.Stderr)
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})), f, nil
}
