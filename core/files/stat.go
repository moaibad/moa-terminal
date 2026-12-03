package files

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"moa/proto"
)

// countBudget stops a folder's tally from walking a whole node_modules
// before a delete dialog can open. Past it the answer says Partial, and
// the dialog says "more than".
const countBudget = 50000

// Stat is what one entry is: for a file its size, for a folder how much
// it holds. The delete dialog asks, so that it can name what it is about
// to remove before it removes it.
func Stat(root, rel string) (proto.FileStat, error) {
	abs, clean, err := resolve(root, rel)
	if err != nil {
		return proto.FileStat{}, err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return proto.FileStat{}, fmt.Errorf("files: %w", err)
	}
	out := proto.FileStat{Path: clean, Dir: info.IsDir()}
	if !info.IsDir() {
		out.Size = info.Size()
		return out, nil
	}
	seen := 0
	_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == abs {
			return nil
		}
		if seen++; seen > countBudget {
			out.Partial = true
			return fs.SkipAll
		}
		if d.IsDir() {
			out.Folders++
			return nil
		}
		out.Files++
		if fi, err := d.Info(); err == nil {
			out.Size += fi.Size()
		}
		return nil
	})
	return out, nil
}
