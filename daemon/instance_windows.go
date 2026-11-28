//go:build windows

package daemon

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// acquireInstance uses a named mutex: Windows destroys it with the last
// handle, so it can never be left behind by a crashed daemon.
func acquireInstance(stateDir string) (func(), error) {
	abs, err := filepath.Abs(stateDir)
	if err != nil {
		return nil, err
	}
	// Paths are case-insensitive on Windows; the name allows no backslashes.
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(abs))))
	name, err := windows.UTF16PtrFromString(`Local\moa-daemon-` + hex.EncodeToString(sum[:16]))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return nil, ErrRunning
	}
	if err != nil {
		return nil, fmt.Errorf("instance lock: %w", err)
	}
	return func() { _ = windows.CloseHandle(h) }, nil
}
