package files

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// errOutside is what every path guard answers with, so no caller can tell
// a folder that exists outside the project from one that does not.
var errOutside = errors.New("files: that path is outside the project folder")

// resolve turns a path the panel sent into an absolute one inside root,
// and hands back the cleaned relative form to answer with. Every call that
// opens, writes or removes anything goes through it: the panel is UI code
// and its paths are input, so "../../.ssh/id_rsa" must stop here and not
// at os.Open. A link inside the folder pointing out is caught too, by
// resolving what exists of the path and checking that again.
func resolve(root, rel string) (abs, clean string, err error) {
	if root == "" {
		return "", "", errors.New("files: the session has no project folder")
	}
	if strings.ContainsRune(rel, 0) {
		return "", "", errOutside
	}
	slash := filepath.ToSlash(rel)
	if path.IsAbs(slash) || filepath.IsAbs(rel) || hasDrive(rel) {
		return "", "", errOutside
	}
	// A ".." is refused outright rather than cleaned away. The panel never
	// sends one, so it is either a bug or an attempt; turning "../x" into
	// "x" would quietly act on a different file than the one asked for.
	for _, seg := range strings.Split(slash, "/") {
		if seg == ".." {
			return "", "", errOutside
		}
	}
	clean = strings.TrimPrefix(path.Clean("/"+slash), "/")
	if clean == "." {
		clean = ""
	}
	abs = filepath.Join(root, filepath.FromSlash(clean))
	if !within(root, abs) {
		return "", "", errOutside
	}
	// Both sides go through the links: a project folder is often reached
	// by one itself (/var is /private/var on a Mac), and comparing a
	// resolved path against an unresolved root would refuse everything.
	if real, ok := realPath(abs); ok {
		realRoot, ok := realPath(root)
		if !ok {
			realRoot = root
		}
		if !within(realRoot, real) {
			return "", "", errOutside
		}
	}
	return abs, clean, nil
}

// Contained is resolve the other way round: an absolute path (one an agent
// printed, say) turned into a path relative to root, or refused.
func Contained(root, abs string) (string, error) {
	if root == "" || abs == "" {
		return "", errOutside
	}
	rel, err := filepath.Rel(root, filepath.Clean(abs))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errOutside
	}
	if rel == "." {
		return "", nil
	}
	return filepath.ToSlash(rel), nil
}

// within reports that abs is root or sits under it.
func within(root, abs string) bool {
	root = filepath.Clean(root)
	if abs == root {
		return true
	}
	return strings.HasPrefix(abs, root+string(filepath.Separator))
}

// realPath follows links as far as the path exists. A path whose last
// segments are not there yet (a file about to be made) resolves its
// closest existing parent instead, which is the part links could hide in.
func realPath(abs string) (string, bool) {
	p := abs
	var tail []string
	for i := 0; i < 64; i++ {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			for j := len(tail) - 1; j >= 0; j-- {
				real = filepath.Join(real, tail[j])
			}
			return real, true
		}
		parent := filepath.Dir(p)
		if parent == p {
			return "", false
		}
		tail = append(tail, filepath.Base(p))
		p = parent
	}
	return "", false
}

// hasDrive spots a Windows path like C:\x or C:x, which filepath.IsAbs
// does not call absolute on a Mac but which must never be joined to root.
func hasDrive(p string) bool {
	return len(p) >= 2 && p[1] == ':' && isLetter(p[0])
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// newName checks a name the user typed for a new file, folder or rename.
// It is a name, not a path: a slash in it would place the entry somewhere
// the panel never showed.
func newName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("files: %q is not a name", name)
	}
	return name, nil
}
