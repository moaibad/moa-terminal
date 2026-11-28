package launcher

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrNotFound means the program is not on PATH (and no override was set).
var ErrNotFound = errors.New("not found on PATH")

// lookPath searches an explicit PATH/PATHEXT (not the daemon's own env).
func lookPath(name, pathVar, pathext string) (string, error) {
	if strings.ContainsAny(name, `\/`) {
		if isExecutable(name) {
			return name, nil
		}
		return "", fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	exts := []string{""}
	if runtime.GOOS == "windows" {
		if pathext == "" {
			pathext = ".COM;.EXE;.BAT;.CMD"
		}
		exts = nil
		if filepath.Ext(name) != "" {
			exts = append(exts, "")
		}
		for _, e := range strings.Split(pathext, ";") {
			if e = strings.TrimSpace(e); e != "" {
				exts = append(exts, strings.ToLower(e))
			}
		}
	}
	for _, dir := range filepath.SplitList(pathVar) {
		dir = strings.Trim(dir, `"`)
		// A relative entry (".") would resolve against whatever folder the
		// program is started in, i.e. the user's project.
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		for _, e := range exts {
			p := filepath.Join(dir, name+e)
			if isExecutable(p) {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("%s: %w", name, ErrNotFound)
}

func isExecutable(p string) bool {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return st.Mode()&0o111 != 0
}
