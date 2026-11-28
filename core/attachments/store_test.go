package attachments

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func TestPutWritesInsideDayFolder(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)
	s := Store{Dir: root, Now: func() time.Time { return now }}
	p, err := s.Put(`..\..\evil/../shot.png`, b64([]byte("png")))
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(p) {
		t.Fatalf("path not absolute: %s", p)
	}
	if filepath.Dir(p) != filepath.Join(root, "2026-11-28") {
		t.Fatalf("wrong folder: %s", p)
	}
	base := filepath.Base(p)
	if len(base) != len("12345678-shot.png") || !strings.HasSuffix(base, "-shot.png") {
		t.Fatalf("wrong name: %s", base)
	}
	if b, _ := os.ReadFile(p); string(b) != "png" {
		t.Fatalf("content %q", b)
	}
	p2, err := s.Put("shot.png", b64([]byte("x")))
	if err != nil || p2 == p {
		t.Fatalf("second put: %s %v", p2, err)
	}
}

func TestPutSizeLimit(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if _, err := s.Put("big.bin", b64(make([]byte, MaxBytes+1))); err == nil {
		t.Fatal("over the limit was accepted")
	}
	if _, err := s.Put("ok.bin", b64(make([]byte, MaxBytes))); err != nil {
		t.Fatalf("at the limit: %v", err)
	}
	if _, err := s.Put("bad.bin", "not base64!"); err == nil {
		t.Fatal("bad base64 accepted")
	}
}

func TestSafeName(t *testing.T) {
	cases := map[string]string{
		"shot.png":                      "shot.png",
		`C:\Users\me\report v2.pdf`:     "report v2.pdf",
		"../../etc/passwd":              "passwd",
		"a\x00b\x1fc\u202e.txt":         "a_b_c_.txt",
		`we<ir>d:na"me|?*.md`:           "we_ir_d_na_me___.md",
		"trailing. . ":                  "trailing",
		"":                              "file",
		"..":                            "file",
		".png":                          "file.png",
		"CON.txt":                       "_CON.txt",
		"com1":                          "_com1",
		"tab\tname.go":                  "tab name.go",
		strings.Repeat("x", 300) + ".c": strings.Repeat("x", maxNameRunes) + ".c",
	}
	for in, want := range cases {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanupByAge(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)
	s := Store{Dir: root, Now: func() time.Time { return now }}
	oldDay := filepath.Join(root, "2026-11-01")
	mixedDay := filepath.Join(root, "2026-11-13")
	for _, d := range []string{oldDay, mixedDay} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p string, age time.Duration) {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(-age)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(oldDay, "a-old.png")
	stale := filepath.Join(mixedDay, "b-stale.png")
	fresh := filepath.Join(mixedDay, "c-fresh.png")
	write(old, 27*24*time.Hour)
	write(stale, MaxAge+time.Hour)
	write(fresh, MaxAge-time.Hour)
	// Something outside the folder must survive whatever its age.
	outside := filepath.Join(t.TempDir(), "keep.txt")
	write(outside, 100*24*time.Hour)

	if err := s.Cleanup(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{old, stale, oldDay} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s still there", p)
		}
	}
	for _, p := range []string{fresh, mixedDay, outside} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s removed: %v", p, err)
		}
	}
}

func TestCleanupMissingFolder(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "nope")}
	if err := s.Cleanup(); err != nil {
		t.Fatal(err)
	}
}
