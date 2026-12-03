package files

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"moa/proto"
)

// maxDirEntries bounds one directory's answer. A folder with more than
// this is a generated one nobody reads top to bottom, and the panel says
// so rather than drawing ten thousand rows.
const maxDirEntries = 2000

// Dir lists one directory of the project folder: folders first, then
// names, with what git says about each entry. One directory per call, so
// a deep tree costs nothing until it is opened.
func Dir(root, rel string, st *Status) (proto.DirListing, error) {
	abs, clean, err := resolve(root, rel)
	if err != nil {
		return proto.DirListing{}, err
	}
	des, err := os.ReadDir(abs)
	if err != nil {
		return proto.DirListing{}, fmt.Errorf("files: %w", err)
	}
	out := proto.DirListing{Path: clean, Root: root, Entries: []proto.DirEntry{}}
	for _, de := range des {
		name := de.Name()
		// .git holds the repository itself: the Git tab is how moa shows
		// it, and nobody should be able to rename it from a file tree.
		if clean == "" && name == ".git" {
			continue
		}
		// A link is listed as a plain entry and never opened as a folder:
		// following one is how a tree walks into a loop, or out of the
		// project altogether.
		isDir := de.IsDir() && de.Type()&fs.ModeSymlink == 0
		p := path.Join(clean, name)
		e := proto.DirEntry{Name: name, Dir: isDir, Status: st.of(p, isDir), Ignored: st.ignores(p)}
		if info, err := de.Info(); err == nil {
			e.Modified = info.ModTime()
			if !isDir {
				e.Size = info.Size()
			}
		}
		out.Entries = append(out.Entries, e)
	}
	sortEntries(out.Entries)
	if len(out.Entries) > maxDirEntries {
		out.Entries = out.Entries[:maxDirEntries]
		out.Truncated = true
	}
	return out, nil
}

// sortEntries puts folders first, then sorts by name the way a person
// reads it: case does not decide the order, but still breaks a tie so the
// listing is the same every time.
func sortEntries(es []proto.DirEntry) {
	sort.SliceStable(es, func(i, j int) bool {
		if es[i].Dir != es[j].Dir {
			return es[i].Dir
		}
		a, b := strings.ToLower(es[i].Name), strings.ToLower(es[j].Name)
		if a != b {
			return a < b
		}
		return es[i].Name < es[j].Name
	})
}
