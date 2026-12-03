package files

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"moa/proto"
)

// Change makes, renames, copies or removes one entry of the project
// folder, and hands back where it ended up. It is the user's own doing in
// every case — the panel asked because they clicked — and it never reaches
// outside the folder of the session that asked.
func Change(root string, c proto.FilesChange) (proto.FileChanged, error) {
	abs, clean, err := resolve(root, c.Path)
	if err != nil {
		return proto.FileChanged{}, err
	}
	switch c.Change {
	case proto.FileNewFile, proto.FileNewFolder:
		return create(root, abs, clean, c)
	case proto.FileRename:
		return rename(root, abs, clean, c.Name)
	case proto.FileDuplicate:
		return duplicate(root, abs, clean)
	case proto.FileDelete:
		return remove(abs, clean)
	}
	return proto.FileChanged{}, fmt.Errorf("files: no such change %q", c.Change)
}

// create makes a new file or folder inside Path, which is a folder.
func create(root, abs, clean string, c proto.FilesChange) (proto.FileChanged, error) {
	name, err := newName(c.Name)
	if err != nil {
		return proto.FileChanged{}, err
	}
	target, to, err := resolve(root, path.Join(clean, name))
	if err != nil {
		return proto.FileChanged{}, err
	}
	if c.Change == proto.FileNewFolder {
		if err := os.Mkdir(target, 0o755); err != nil {
			return proto.FileChanged{}, fmt.Errorf("files: %w", err)
		}
		return proto.FileChanged{Path: to}, nil
	}
	// O_EXCL: a new file never silently empties one that is already there.
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return proto.FileChanged{}, fmt.Errorf("files: %w", err)
	}
	return proto.FileChanged{Path: to}, f.Close()
}

func rename(root, abs, clean, want string) (proto.FileChanged, error) {
	if clean == "" {
		return proto.FileChanged{}, errors.New("files: the project folder itself cannot be renamed here")
	}
	name, err := newName(want)
	if err != nil {
		return proto.FileChanged{}, err
	}
	target, to, err := resolve(root, path.Join(path.Dir(clean), name))
	if err != nil {
		return proto.FileChanged{}, err
	}
	if target == abs {
		return proto.FileChanged{Path: clean}, nil
	}
	// Rename would replace it without a word; on a case-only change the
	// same path exists by definition, so that one is let through.
	if _, err := os.Lstat(target); err == nil && !strings.EqualFold(target, abs) {
		return proto.FileChanged{}, fmt.Errorf("files: %s already exists", name)
	}
	if err := os.Rename(abs, target); err != nil {
		return proto.FileChanged{}, fmt.Errorf("files: %w", err)
	}
	return proto.FileChanged{Path: to}, nil
}

func duplicate(root, abs, clean string) (proto.FileChanged, error) {
	if clean == "" {
		return proto.FileChanged{}, errors.New("files: the project folder itself cannot be copied here")
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return proto.FileChanged{}, fmt.Errorf("files: %w", err)
	}
	to, err := freeName(root, clean)
	if err != nil {
		return proto.FileChanged{}, err
	}
	target := filepath.Join(root, filepath.FromSlash(to))
	if info.IsDir() {
		err = copyTree(abs, target)
	} else {
		err = copyFile(abs, target, info.Mode().Perm())
	}
	if err != nil {
		return proto.FileChanged{}, fmt.Errorf("files: %w", err)
	}
	return proto.FileChanged{Path: to}, nil
}

// freeName is "name copy", then "name copy 2" and so on: the first that
// nothing holds. An extension stays an extension, so a copy of main.go
// is still a Go file.
func freeName(root, clean string) (string, error) {
	dir, base := path.Dir(clean), path.Base(clean)
	if dir == "." {
		dir = ""
	}
	ext := path.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for i := 1; i < 1000; i++ {
		name := stem + " copy" + ext
		if i > 1 {
			name = stem + " copy " + strconv.Itoa(i) + ext
		}
		try := path.Join(dir, name)
		abs, to, err := resolve(root, try)
		if err != nil {
			return "", err
		}
		if _, err := os.Lstat(abs); os.IsNotExist(err) {
			return to, nil
		}
	}
	return "", errors.New("files: no free name for a copy")
}

func copyFile(from, to string, mode os.FileMode) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return atomicWrite(to, data, mode)
}

// copyTree copies a folder, links and all — a link is copied as a link, so
// a copy never silently walks into whatever it points at.
func copyTree(from, to string) error {
	info, err := os.Lstat(from)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(from)
		if err != nil {
			return err
		}
		return os.Symlink(target, to)
	case info.IsDir():
		if err := os.Mkdir(to, info.Mode().Perm()); err != nil {
			return err
		}
		des, err := os.ReadDir(from)
		if err != nil {
			return err
		}
		for _, de := range des {
			if err := copyTree(filepath.Join(from, de.Name()), filepath.Join(to, de.Name())); err != nil {
				return err
			}
		}
		return nil
	case info.Mode().IsRegular():
		return copyFile(from, to, info.Mode().Perm())
	}
	return nil // a device or socket in a project folder is not ours to copy
}

func remove(abs, clean string) (proto.FileChanged, error) {
	if clean == "" {
		return proto.FileChanged{}, errors.New("files: the project folder itself cannot be deleted here")
	}
	if err := os.RemoveAll(abs); err != nil {
		return proto.FileChanged{}, fmt.Errorf("files: %w", err)
	}
	return proto.FileChanged{Path: ""}, nil
}
