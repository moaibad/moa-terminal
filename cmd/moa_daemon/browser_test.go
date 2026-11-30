package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"moa/core/browser"
)

func envWith(id string) func(string) string {
	return func(k string) string {
		if k == "MOA_SESSION_ID" {
			return id
		}
		return ""
	}
}

func TestParseBrowserArgs(t *testing.T) {
	cases := []struct {
		argv    []string
		env     string
		want    browserArgs
		wantErr string
	}{
		{argv: nil, want: browserArgs{help: true}},
		{argv: []string{"--help"}, want: browserArgs{help: true}},
		{argv: []string{"help"}, want: browserArgs{help: true}},
		{argv: []string{"open", "example.com"}, env: "s1",
			want: browserArgs{session: "s1", action: "open", args: []string{"example.com"}}},
		{argv: []string{"--session", "s2", "reload"}, env: "s1",
			want: browserArgs{session: "s2", action: "reload"}},
		{argv: []string{"--session=s3", "click", "4"},
			want: browserArgs{session: "s3", action: "click", args: []string{"4"}}},
		{argv: []string{"fill", "2", "hello", "world"}, env: "s1",
			want: browserArgs{session: "s1", action: "fill", args: []string{"2", "hello world"}}},
		{argv: []string{"fill", "#q", ""}, env: "s1",
			want: browserArgs{session: "s1", action: "fill", args: []string{"#q", ""}}},
		{argv: []string{"screenshot"}, env: "s1",
			want: browserArgs{session: "s1", action: "screenshot"}},
		{argv: []string{"screenshot", "shot.png"}, env: "s1",
			want: browserArgs{session: "s1", action: "screenshot", file: "shot.png"}},
		{argv: []string{"screenshot", "a.png", "b.png"}, env: "s1", wantErr: "at most one FILE"},
		{argv: []string{"reload"}, wantErr: "no session"},
		{argv: []string{"dance"}, env: "s1", wantErr: "unknown browser action"},
		{argv: []string{"open"}, env: "s1", wantErr: "takes 1 argument"},
		{argv: []string{"fill", "2"}, env: "s1", wantErr: "takes 2 argument"},
		{argv: []string{"back", "x"}, env: "s1", wantErr: "takes 0 argument"},
		{argv: []string{"--session"}, wantErr: "needs an ID"},
		{argv: []string{"--bogus", "reload"}, env: "s1", wantErr: "unknown flag"},
	}
	for _, c := range cases {
		got, err := parseBrowserArgs(c.argv, envWith(c.env))
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%q: err = %v, want %q", c.argv, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.argv, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %+v, want %+v", c.argv, got, c.want)
		}
	}
}

func TestUsageNamesEveryAction(t *testing.T) {
	for _, a := range []string{"open URL", "snapshot", "click REF", "fill REF TEXT", "screenshot [FILE]", "back", "forward", "reload", "MOA_SESSION_ID", "--session"} {
		if !strings.Contains(browser.Tool().Help(), a) {
			t.Errorf("usage does not mention %q", a)
		}
	}
}

func TestSaveScreenshot(t *testing.T) {
	dir := t.TempDir()
	png := []byte("\x89PNG\r\n\x1a\nfake")
	b64 := base64.StdEncoding.EncodeToString(png)
	now := time.Date(2026, 11, 29, 15, 4, 5, 123_000_000, time.UTC)

	attach := filepath.Join(dir, "attachments") // created on demand
	p, err := saveScreenshot(b64, "", attach, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(attach, "screenshot-20261129-150405-123.png"); p != want {
		t.Fatalf("path = %s, want %s", p, want)
	}
	if b, _ := os.ReadFile(p); string(b) != string(png) {
		t.Fatal("wrong bytes written")
	}

	named := filepath.Join(dir, "named.png")
	if p, err := saveScreenshot("data:image/png;base64,"+b64, named, attach, now); err != nil || p != named {
		t.Fatalf("p = %s, err = %v", p, err)
	}
	if _, err := saveScreenshot("", "", attach, now); err == nil {
		t.Fatal("empty image accepted")
	}
	if _, err := saveScreenshot("!!", "", attach, now); err == nil {
		t.Fatal("bad base64 accepted")
	}
}
