package canvas

import (
	"errors"
	"path"
	"strings"
)

// ErrOutside is what every path guard answers with, so no caller can tell a
// path that exists outside the canvas root from one that does not.
//
// The real guard is os.Root, which refuses "..", an absolute path and a link
// whose target leaves the root, and does so for every segment as it walks:
// the part a check-then-open written by hand gets wrong. What is here checks
// the shape of a path before it is joined, so a bad one is refused with a
// clear error rather than as a missing file. core/files has its own guard
// for the user's project folder; the two domains do not import each other,
// and this one answers URLs rather than a panel.
var ErrOutside = errors.New("canvas: that path is outside the canvas folder")

// Rel joins the parts of a path inside the canvas root and checks them. A
// ".." is refused outright rather than cleaned away: turning "../x" into "x"
// would quietly act on a different file than the one asked for.
func Rel(parts ...string) (string, error) {
	var segs []string
	for _, p := range parts {
		for _, seg := range strings.Split(strings.ReplaceAll(p, `\`, "/"), "/") {
			switch seg {
			case "", ".":
				continue
			case "..":
				return "", ErrOutside
			}
			if strings.ContainsRune(seg, 0) || hasDrive(seg) {
				return "", ErrOutside
			}
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return "", nil
	}
	joined := path.Join(segs...)
	if joined == "." || strings.HasPrefix(joined, "..") {
		return "", ErrOutside
	}
	return joined, nil
}

// hasDrive spots a Windows path like C:\x or C:x, which is not absolute on
// a Mac but must never be joined to the root.
func hasDrive(p string) bool {
	return len(p) >= 2 && p[1] == ':' && isLetter(p[0])
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// Name checks a name typed for a new canvas, page or frame. It is a name,
// not a path: a slash would place it somewhere the board never showed.
func Name(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) ||
		strings.HasPrefix(name, ".") || hasDrive(name) {
		return "", ErrOutside
	}
	return name, nil
}
