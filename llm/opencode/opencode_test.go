package opencode_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sokool/ion"
	"github.com/sokool/ion/llm"
	. "github.com/sokool/ion/llm/opencode"
)

func TestNewCompleter(t *testing.T) {
	var got *http.Request
	ion.Endpoints.Handler(func(r *http.Request, w *httptest.ResponseRecorder) {
		got = r
		w.WriteString(`{"status":"completed","stop_reason":"end_turn"}`)
	}, "opencode.test")
	t.Cleanup(func() { delete(ion.Endpoints, "opencode.test") })
	api, err := ion.APIFromURL("https://bearer:key@opencode.test/inference")
	if err != nil {
		t.Fatal(err)
	}
	c := NewCompleter(api)

	cases := map[string]struct {
		model, path string
	}{
		"claude speaks messages": {"claude-haiku", "/inference/anthropic/v1/messages"},
		"gemini speaks interactions": {
			"gemini-flash", "/inference/google/v1beta/interactions",
		},
		"gpt speaks responses":   {"gpt-6", "/inference/openai/v1/responses"},
		"others speak responses": {"kimi-k3", "/inference/openai/v1/responses"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := llm.Prompt{Model: tc.model, Session: "chat-1"}
			if _, err := c.Complete(context.Background(), p); err != nil {
				t.Fatal(err)
			}
			if got.URL.Path != tc.path {
				t.Fatalf("path = %s, want %s", got.URL.Path, tc.path)
			}
			auth, session := got.Header.Get("Authorization"), got.Header["x-opencode-session"]
			if auth != "Bearer key" || len(session) != 1 || session[0] != "chat-1" {
				t.Fatalf("headers = %v", got.Header)
			}
		})
	}
}
