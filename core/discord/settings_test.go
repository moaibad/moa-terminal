package discord

import (
	"testing"

	"moa/proto"
)

func TestNormalizeDefaults(t *testing.T) {
	s := normalize(proto.DiscordSettings{Show: "bogus"})
	if s.Enabled || s.Show != ShowProject || s.HiddenProjects == nil || s.Buttons == nil {
		t.Fatalf("%+v", s)
	}
}

func TestValidate(t *testing.T) {
	ok, err := validate(proto.DiscordSettings{Show: ShowTitle, Buttons: []proto.DiscordButton{{}, {Label: " Site ", URL: " https://moa.dev "}}})
	if err != nil || len(ok.Buttons) != 1 || ok.Buttons[0] != (proto.DiscordButton{Label: "Site", URL: "https://moa.dev"}) {
		t.Fatalf("%+v %v", ok, err)
	}
	bad := []proto.DiscordSettings{
		{Show: "everything"},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{URL: "https://a.b"}}},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{Label: "x", URL: "javascript:alert(1)"}}},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{Label: "1", URL: "https://a.b"}, {Label: "2", URL: "https://a.b"}, {Label: "3", URL: "https://a.b"}}},
	}
	for _, b := range bad {
		if _, err := validate(b); err == nil {
			t.Errorf("validate(%+v) accepted", b)
		}
	}
}
