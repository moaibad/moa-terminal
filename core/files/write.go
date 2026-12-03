package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"moa/proto"
)

// ErrChanged is a save refused because the file moved on underneath. The
// UI shows it as a notice with Reload and Overwrite, never as a failure.
var ErrChanged = errors.New("files: the file changed on disk since it was read")

// Write saves a file, keeping what is there until the new text is safely
// down: the text goes to a temporary file beside it and is renamed over
// the old one, so a crash or a full disk loses the change, never the file.
//
// Unless is the Modified the editor last read. A save is refused when the
// file has changed since, because in moa the agent in the tab edits the
// same folder while the panel is open; Force saves regardless.
func Write(root string, w proto.FilesWrite) (proto.FileWritten, error) {
	abs, clean, err := resolve(root, w.Path)
	if err != nil {
		return proto.FileWritten{}, err
	}
	info, err := os.Stat(abs)
	switch {
	case err == nil && info.IsDir():
		return proto.FileWritten{}, errors.New("files: that is a folder")
	case err == nil && !w.Force && !w.Unless.IsZero() && info.ModTime().After(w.Unless):
		return proto.FileWritten{}, ErrChanged
	case err != nil && !os.IsNotExist(err):
		return proto.FileWritten{}, fmt.Errorf("files: %w", err)
	}
	mode := os.FileMode(0o644)
	if info != nil {
		mode = info.Mode().Perm()
	}
	if err := atomicWrite(abs, []byte(w.Text), mode); err != nil {
		return proto.FileWritten{}, fmt.Errorf("files: %w", err)
	}
	out := proto.FileWritten{Path: clean, Size: int64(len(w.Text)), Modified: time.Now()}
	if after, err := os.Stat(abs); err == nil {
		out.Modified = after.ModTime()
		out.Size = after.Size()
	}
	return out, nil
}

func atomicWrite(abs string, data []byte, mode os.FileMode) error {
	// In the same folder, or the rename would cross a filesystem.
	tmp, err := os.CreateTemp(filepath.Dir(abs), "."+filepath.Base(abs)+".moa*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // a no-op once the rename succeeded
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, abs)
}
