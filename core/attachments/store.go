package attachments

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxBytes is the largest attachment accepted (decoded). The control
	// socket's read limit caps what the UI can send in practice.
	MaxBytes = 20 << 20
	// MaxAge is how long attachments are kept: long enough to resume a
	// conversation that refers to them, short enough not to pile up.
	MaxAge = 14 * 24 * time.Hour

	maxNameRunes = 100
)

// Store writes attachments under one folder and never anywhere else.
type Store struct {
	Dir string
	Now func() time.Time
}

// Put decodes data (base64) and writes it to <Dir>/<yyyy-mm-dd>/<random>-<name>,
// returning the absolute path.
func (s Store) Put(name, data string) (string, error) {
	if base64.StdEncoding.DecodedLen(len(data)) > MaxBytes+3 {
		return "", fmt.Errorf("attachment is larger than %d MB", MaxBytes>>20)
	}
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("attachment data is not base64: %w", err)
	}
	if len(b) > MaxBytes {
		return "", fmt.Errorf("attachment is larger than %d MB", MaxBytes>>20)
	}
	root, err := filepath.Abs(s.Dir)
	if err != nil {
		return "", err
	}
	day := filepath.Join(root, s.now().Format("2006-01-02"))
	if err := os.MkdirAll(day, 0o755); err != nil {
		return "", err
	}
	var rnd [4]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	p := filepath.Join(day, hex.EncodeToString(rnd[:])+"-"+SafeName(name))
	if !inside(root, p) {
		return "", errors.New("attachment path escapes the attachments folder")
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(p)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(p)
		return "", err
	}
	return p, nil
}

// Cleanup removes attachments older than MaxAge and the day folders it
// empties. It only ever touches entries inside Dir.
func (s Store) Cleanup() error {
	root, err := filepath.Abs(s.Dir)
	if err != nil {
		return err
	}
	cutoff := s.now().Add(-MaxAge)
	days, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	var errs []error
	for _, d := range days {
		dir := filepath.Join(root, d.Name())
		if d.Type()&fs.ModeSymlink != 0 || !d.IsDir() {
			// Stray file at the top level (moa never puts one there).
			if info, err := d.Info(); err == nil && info.Mode().IsRegular() && info.ModTime().Before(cutoff) {
				errs = append(errs, os.Remove(dir))
			}
			continue
		}
		files, err := os.ReadDir(dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		left := len(files)
		for _, f := range files {
			info, err := f.Info()
			if err != nil || !info.Mode().IsRegular() || !info.ModTime().Before(cutoff) {
				continue
			}
			if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
				errs = append(errs, err)
				continue
			}
			left--
		}
		if left == 0 {
			_ = os.Remove(dir) // fails harmlessly if a Put just wrote into it
		}
	}
	return errors.Join(errs...)
}

func (s Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// SafeName reduces a user-supplied file name to a plain basename that is
// valid on Windows, keeping its extension so agents know the file type.
func SafeName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsSpace(r): // tabs and newlines too, before IsControl
			b.WriteRune(' ')
		case r == utf8.RuneError, unicode.IsControl(r), unicode.Is(unicode.Cf, r), strings.ContainsRune(`<>:"|?*`, r):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	// Windows drops trailing dots and spaces, which would change the name.
	name = strings.TrimRight(strings.TrimLeft(b.String(), " "), " .")
	ext := filepath.Ext(name)
	if utf8.RuneCountInString(ext) > 16 {
		ext = ""
	}
	base := strings.TrimSuffix(name, ext)
	if r := []rune(base); len(r) > maxNameRunes {
		base = strings.TrimRight(string(r[:maxNameRunes]), " .")
	}
	if base == "" {
		base = "file"
	}
	if reserved(base) {
		base = "_" + base
	}
	return base + ext
}

// reserved reports Windows device names, which can't be file names even
// with an extension.
func reserved(base string) bool {
	u := strings.ToUpper(base)
	if i := strings.IndexByte(u, '.'); i >= 0 {
		u = u[:i]
	}
	switch u {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(u) == 4 && (strings.HasPrefix(u, "COM") || strings.HasPrefix(u, "LPT")) && u[3] >= '0' && u[3] <= '9' {
		return true
	}
	return false
}

func inside(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != "." && !filepath.IsAbs(rel) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
