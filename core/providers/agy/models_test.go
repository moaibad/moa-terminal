package agy

import (
	"reflect"
	"strings"
	"testing"

	"moa/proto"
)

const modelsOut = "Fetching available models...\n" +
	"gemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\n" +
	"gemini-4-hydrogen-xhigh\tGemini 4 Hydrogen (XHigh)\n" +
	"gemini-4-hydrogen-medium\tGemini 4 Hydrogen (Medium)\n" +
	"gemini-4-hydrogen-low\tGemini 4 Hydrogen (Low)\n" +
	"gemini-3.8-flash-high\tGemini 3.8 Flash (High)\n" +
	"gemini-3.8-flash-medium\tGemini 3.8 Flash (Medium)\n" +
	"gemini-3.8-flash-low\tGemini 3.8 Flash (Low)\n" +
	"claude-sonnet-4-6\tClaude Sonnet 4.6 (Thinking)\n" +
	"claude-opus-4-6-thinking\tClaude Opus 4.6 (Thinking)\n" +
	"gpt-oss-120b-medium\tGPT-OSS 120B (Medium)\n"

func TestGroupModels(t *testing.T) {
	got := GroupModels(ParseModels(modelsOut))
	want := []proto.ModelOption{
		{ID: "gemini-4-hydrogen", Name: "Gemini 4 Hydrogen", Efforts: []string{"low", "medium", "high", "xhigh"}},
		{ID: "gemini-3.8-flash", Name: "Gemini 3.8 Flash", Efforts: []string{"low", "medium", "high"}},
		{ID: "claude-sonnet-4-6", Name: "Claude Sonnet 4.6 (Thinking)"},
		{ID: "claude-opus-4-6-thinking", Name: "Claude Opus 4.6 (Thinking)"},
		{ID: "gpt-oss-120b-medium", Name: "GPT-OSS 120B (Medium)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestGroupModelsKeepsPlainBase(t *testing.T) {
	// A base that is also a plain id must not swallow its variants.
	raw := ParseModels("foo\tFoo\nfoo-high\tFoo (High)\nfoo-low\tFoo (Low)\n")
	if got := GroupModels(raw); len(got) != 3 || got[1].ID != "foo-high" || got[1].Efforts != nil {
		t.Fatalf("got %+v", got)
	}
}

func TestStripLevelName(t *testing.T) {
	for in, want := range map[string]string{
		"Gemini 4 Hydrogen (High)":     "Gemini 4 Hydrogen",
		"Claude Sonnet 4.6 (Thinking)": "Claude Sonnet 4.6 (Thinking)",
		"(High)":                       "(High)",
		"Plain":                        "Plain",
	} {
		if got := stripLevelName(in, "high"); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

func TestResolveModel(t *testing.T) {
	raw := ParseModels(modelsOut)
	ok := []struct{ model, effort, want string }{
		{"gemini-4-hydrogen", "", "gemini-4-hydrogen-high"}, // agy's first listed level
		{"gemini-4-hydrogen", "xhigh", "gemini-4-hydrogen-xhigh"},
		{"gemini-3.8-flash", "low", "gemini-3.8-flash-low"},
		{"gemini-3.8-flash-low", "", "gemini-3.8-flash-low"}, // an older full pick
		{"gemini-3.8-flash-low", "low", "gemini-3.8-flash-low"},
		{"gemini-3.8-flash-low", "high", "gemini-3.8-flash-high"},
		{"claude-sonnet-4-6", "", "claude-sonnet-4-6"},
		{"gpt-oss-120b-medium", "", "gpt-oss-120b-medium"},
		{"gpt-oss-120b-medium", "medium", "gpt-oss-120b-medium"},
		{"not-listed", "", "not-listed"},
	}
	for _, c := range ok {
		got, err := ResolveModel(raw, c.model, c.effort)
		if err != nil || got != c.want {
			t.Errorf("%s/%s → %q, %v; want %q", c.model, c.effort, got, err, c.want)
		}
	}
	bad := []struct{ model, effort, msg string }{
		{"gemini-4-hydrogen", "max", "no \"max\" effort"},
		{"gemini-3.8-flash-low", "xhigh", "no \"xhigh\" effort"},
		{"claude-sonnet-4-6", "high", "no effort setting"},
		{"gpt-oss-120b-medium", "high", "no effort setting"},
	}
	for _, c := range bad {
		if _, err := ResolveModel(raw, c.model, c.effort); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s/%s: err %v, want %q", c.model, c.effort, err, c.msg)
		}
	}
}
