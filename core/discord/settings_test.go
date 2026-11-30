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
	good := proto.DiscordSettings{Show: ShowProject, ModelIn: ModelInStatus, Sessions: SessionsFixed, SessionCount: 7, ElapsedOffset: 90}
	if got, err := validate(good); err != nil || got.SessionCount != 7 || got.ElapsedOffset != 90 || got.ModelIn != ModelInStatus {
		t.Fatalf("%+v %v", got, err)
	}
	ok, err := validate(proto.DiscordSettings{Show: ShowTitle, Buttons: []proto.DiscordButton{{}, {Label: " Site ", URL: " https://moa.dev "}}})
	if err != nil || len(ok.Buttons) != 1 || ok.Buttons[0] != (proto.DiscordButton{Label: "Site", URL: "https://moa.dev"}) {
		t.Fatalf("%+v %v", ok, err)
	}
	bad := []proto.DiscordSettings{
		{Show: "everything"},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{URL: "https://a.b"}}},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{Label: "x", URL: "javascript:alert(1)"}}},
		{Show: ShowProject, Buttons: []proto.DiscordButton{{Label: "1", URL: "https://a.b"}, {Label: "2", URL: "https://a.b"}, {Label: "3", URL: "https://a.b"}}},
		{Show: ShowProject, ModelIn: "title"},
		{Show: ShowProject, HarnessIn: "title"},
		{Show: ShowProject, Provider: "gemini"},
		{Show: ShowProject, Sessions: "many"},
		{Show: ShowProject, Sessions: SessionsFixed},
		{Show: ShowProject, Sessions: SessionsFixed, SessionCount: 1000},
		{Show: ShowProject, ElapsedOffset: -5},
		{Show: ShowProject, ElapsedOffset: 1000 * 60},
	}
	for _, b := range bad {
		if _, err := validate(b); err == nil {
			t.Errorf("validate(%+v) accepted", b)
		}
	}
}
