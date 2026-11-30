//go:build windows

package discord

import (
	"errors"
	"io"
	"os"
	"strconv"

	"golang.org/x/sys/windows"
)

func pipePaths() []string {
	out := make([]string, 0, 10)
	for i := range 10 {
		out = append(out, `\\.\pipe\discord-ipc-`+strconv.Itoa(i))
	}
	return out
}

// dial opens Discord's named pipe for overlapped I/O: os.NewFile then hands
// it to the runtime's poller, so the reply reader blocking on it does not
// hold up a write the way two calls on a synchronous handle would.
func dial() (io.ReadWriteCloser, error) {
	var last error = errNotRunning
	for _, p := range pipePaths() {
		name, err := windows.UTF16PtrFromString(p)
		if err != nil {
			return nil, err
		}
		h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
		if err == nil {
			return os.NewFile(uintptr(h), p), nil
		}
		if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
			last = err
		}
	}
	return nil, last
}
