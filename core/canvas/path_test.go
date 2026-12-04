package canvas

import "testing"

func TestRelRefusesWhatLeavesTheFolder(t *testing.T) {
	for _, in := range []string{
		"..",
		"../x",
		"deck/../../x",
		"/../x",
		`..\x`,
		`deck\..\..\x`,
		"deck/\x00/x",
		"C:/x",
		"c:x",
		"deck/C:/x",
	} {
		if got, err := Rel(in); err == nil {
			t.Errorf("Rel(%q) = %q, want an error", in, got)
		}
	}
}

func TestRelCleansWhatStays(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{[]string{"deck/01-page/a.html"}, "deck/01-page/a.html"},
		{[]string{"/deck/", "/01-page/", "a.html"}, "deck/01-page/a.html"},
		{[]string{"./deck/./a.html"}, "deck/a.html"},
		{[]string{`deck\01-page\a.html`}, "deck/01-page/a.html"},
		{[]string{""}, ""},
		{[]string{"/"}, ""},
		{nil, ""},
	} {
		got, err := Rel(c.in...)
		if err != nil {
			t.Errorf("Rel(%q) errored: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Rel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestName(t *testing.T) {
	for _, bad := range []string{"", " ", ".", "..", "a/b", `a\b`, ".hidden", "C:x", "a\x00b"} {
		if got, err := Name(bad); err == nil {
			t.Errorf("Name(%q) = %q, want an error", bad, got)
		}
	}
	for _, c := range []struct{ in, want string }{
		{"Files and Git", "Files and Git"},
		{"  spaced  ", "spaced"},
		{"01-page", "01-page"},
	} {
		got, err := Name(c.in)
		if err != nil || got != c.want {
			t.Errorf("Name(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}
