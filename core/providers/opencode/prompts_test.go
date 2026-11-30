package opencode

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"moa/core/providers"
	"moa/proto"
)

// fakeOpencode serves the two places opencode lists requests in, as 1.19.6
// does: the TUI's own asks only in /question and /permission.
func fakeOpencode(t *testing.T, replies *[]string) providers.SessionRef {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/question":
			_, _ = w.Write([]byte(`[
				{"id":"que_mine","sessionID":"ses_mine","questions":[{"question":"Pick red or blue.","header":"Color","options":[{"label":"Red","description":"Choose red"},{"label":"Blue","description":"Choose blue"}]}]},
				{"id":"que_closed","sessionID":"ses_mine","questions":[{"question":"Pick one","header":"X","options":[{"label":"A","description":""}],"custom":false}]},
				{"id":"que_other","sessionID":"ses_other","questions":[{"question":"Not this tab's","header":"Y","options":[]}]},
				{"id":"que_form","sessionID":"ses_mine","questions":[{"question":"one","header":"a","options":[]},{"question":"two","header":"b","options":[]}]}
			]`))
		case "/permission":
			_, _ = w.Write([]byte(`[{"id":"per_mine","sessionID":"ses_mine","permission":"bash","patterns":["rm -rf build"],"metadata":{},"always":[]},
				{"id":"per_other","sessionID":"ses_other","permission":"edit","patterns":["x"],"metadata":{},"always":[]}]`))
		case "/api/session/ses_mine/question":
			// The same request listed here too must not show twice.
			_, _ = w.Write([]byte(`{"data":[{"id":"que_mine","questions":[{"question":"Pick red or blue.","header":"Color","options":[]}]}]}`))
		case "/api/session/ses_mine/permission":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			if r.Method == http.MethodPost {
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				b, _ := json.Marshal(body)
				*replies = append(*replies, r.URL.Path+" "+string(b))
				_, _ = w.Write([]byte("true"))
				return
			}
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return providers.SessionRef{MoaID: "tab1", AgentSessionID: "ses_mine", Meta: map[string]string{"port": u.Port()}}
}

func TestLoadPromptsReadsTheTUIsQuestionsAndPermissions(t *testing.T) {
	var replies []string
	ref := fakeOpencode(t, &replies)
	got, err := New(providers.Deps{}).LoadPrompts(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]proto.Prompt{}
	for _, p := range got {
		if _, dup := byID[p.ID]; dup {
			t.Fatalf("%s listed twice", p.ID)
		}
		byID[p.ID] = p
	}
	if len(got) != 3 {
		t.Fatalf("got %d prompts: %+v", len(got), got)
	}
	q := byID["q:que_mine"]
	if q.Title != "Pick red or blue." || len(q.Options) != 2 || q.Options[1].Label != "Blue" || !q.AllowText {
		t.Fatalf("question: %+v", q)
	}
	if byID["q:que_closed"].AllowText {
		t.Fatal(`"custom": false still allows a typed answer`)
	}
	if p := byID["perm:per_mine"]; p.Title != "Allow bash?" || p.Body != "rm -rf build" {
		t.Fatalf("permission: %+v", p)
	}
}

func TestAnswerPromptRepliesWhereOpencodeListedIt(t *testing.T) {
	var replies []string
	ref := fakeOpencode(t, &replies)
	p := New(providers.Deps{})
	q := proto.Prompt{ID: "q:que_mine", Options: []proto.PromptOption{{ID: "0", Label: "Red"}, {ID: "1", Label: "Blue"}}}
	if _, err := p.AnswerPrompt(context.Background(), ref, q, proto.PromptAnswer{OptionID: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.AnswerPrompt(context.Background(), ref, q, proto.PromptAnswer{Text: "green"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.AnswerPrompt(context.Background(), ref, proto.Prompt{ID: "perm:per_mine"}, proto.PromptAnswer{OptionID: "once"}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`/question/que_mine/reply {"answers":[["Blue"]]}`,
		`/question/que_mine/reply {"answers":[["green"]]}`,
		`/permission/per_mine/reply {"reply":"once"}`,
	}
	if len(replies) != len(want) {
		t.Fatalf("replies %q", replies)
	}
	for i := range want {
		if replies[i] != want[i] {
			t.Errorf("reply %d = %s, want %s", i, replies[i], want[i])
		}
	}
}
