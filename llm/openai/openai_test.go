package openai_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sokool/ion"
	"github.com/sokool/ion/llm"
	. "github.com/sokool/ion/llm/openai"
)

// server answers requests to host with replies, in order, and records them.
type server struct {
	replies []string
	status  int
	bodies  []ion.JSON
	paths   []string
	auth    []string
}

func (s *server) serve(t *testing.T, host string) *ion.API {
	t.Helper()
	ion.Endpoints.Handler(func(r *http.Request, w *httptest.ResponseRecorder) {
		body, _ := io.ReadAll(r.Body)
		s.bodies = append(s.bodies, body)
		s.paths = append(s.paths, r.URL.Path)
		s.auth = append(s.auth, r.Header.Get("Authorization"))
		if s.status != 0 {
			w.WriteHeader(s.status)
		}
		w.WriteString(s.replies[0])
		s.replies = s.replies[1:]
	}, host)
	t.Cleanup(func() { delete(ion.Endpoints, host) })
	api, err := ion.APIFromURL("https://bearer:key@%s", host)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

type City struct {
	Name string `json:"name"`
	Unit string `json:"unit,omitempty" jsonschema:"enum=C,enum=F"`
}

func TestNewCompleter(t *testing.T) {
	s := server{replies: []string{
		`{"status":"completed","output":[
			{"type":"reasoning","id":"rs_1","encrypted_content":"secret","summary":[]},
			{"type":"function_call","call_id":"c1","name":"weather",
			 "arguments":"{\"name\":\"Gdansk\",\"unit\":null}"}],
		  "usage":{"input_tokens":10,"output_tokens":5}}`,
		`{"status":"completed","output":[{"type":"message","role":"assistant",
			"content":[{"type":"output_text","text":"4 degrees"}]}]}`,
	}}
	vendor := "openai-" + ion.UUID()
	llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "openai.test")))
	var tools llm.Tools
	tools.Use("weather", "forecast", func(_ ion.Context, c City) (string, error) {
		return "4 in " + c.Name, nil
	})
	agent := llm.Agent{Model: vendor + "/gpt", Instruction: "be brief", Tools: &tools}

	got, err := agent.Ask[string](context.Background(), "weather?")
	if err != nil || got != "4 degrees" {
		t.Fatalf("Ask() = %q, %v", got, err)
	}
	if s.paths[0] != "/v1/responses" || s.auth[0] != "Bearer key" {
		t.Fatalf("request to %s with %q", s.paths[0], s.auth[0])
	}
	sent := map[string]string{
		"model":                       "gpt",
		"instructions":                "be brief",
		"store":                       "false",
		"input.0.content":             "weather?",
		"tools.0.name":                "weather",
		"tools.0.strict":              "true",
		"tools.0.parameters.required": `["name","unit"]`,
		"tools.0.parameters.properties.unit.type": `["string","null"]`,
		"tools.0.parameters.properties.unit.enum": `["C","F",null]`,
	}
	for path, want := range sent {
		if got := s.bodies[0].Text(path); got != want {
			t.Errorf("first request %s = %s, want %s", path, got, want)
		}
	}
	replayed := map[string]string{
		"input.1.encrypted_content": "secret",
		"input.2.type":              "function_call",
		"input.3.type":              "function_call_output",
		"input.3.call_id":           "c1",
		"input.3.output":            `"4 in Gdansk"`,
	}
	for path, want := range replayed {
		if got := s.bodies[1].Text(path); got != want {
			t.Errorf("second request %s = %s, want %s", path, got, want)
		}
	}
}

func TestNewCompleter_rebuildsHistory(t *testing.T) {
	s := server{replies: []string{`{"status":"completed","output":[]}`}}
	c := NewCompleter(s.serve(t, "openai-history.test"))
	call, err := llm.NewInvocation("c1", "weather", ion.JSON(`{"name":"Gdansk"}`))
	if err != nil {
		t.Fatal(err)
	}
	turn, err := llm.NewMessage(llm.RoleAssistant, "checking", call)
	if err != nil {
		t.Fatal(err)
	}

	p := llm.Prompt{History: []llm.Message{turn}}

	if _, err := c.Complete(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"input.0.content":   "checking",
		"input.1.type":      "function_call",
		"input.1.arguments": `{"name":"Gdansk"}`,
		"input.2.type":      "function_call_output",
	}
	for path, value := range want {
		if got := s.bodies[0].Text(path); got != value {
			t.Errorf("request %s = %s, want %s", path, got, value)
		}
	}
}

func TestNewCompleter_errors(t *testing.T) {
	cases := map[string]struct {
		reply  string
		status int
		want   error
	}{
		"cut off by the token limit": {
			reply: `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"}}`,
			want:  llm.ErrTruncated,
		},
		"stopped by the content filter": {
			reply: `{"status":"incomplete","incomplete_details":{"reason":"content_filter"}}`,
			want:  llm.ErrRefused,
		},
		"refused by the model": {
			reply: `{"status":"completed","output":[{"type":"message",
				"content":[{"type":"refusal","refusal":"no"}]}]}`,
			want: llm.ErrRefused,
		},
		"failed response": {reply: `{"status":"failed"}`, want: llm.ErrLLM},
		"http error":      {reply: `{"error":"bad"}`, status: 400, want: llm.ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := server{replies: []string{tc.reply}, status: tc.status}
			vendor := "openai-" + ion.UUID()
			llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "openai-errors.test")))
			agent := llm.Agent{Model: vendor + "/gpt"}

			_, err := agent.Ask[string](context.Background(), "hi")
			if !errors.Is(err, tc.want) {
				t.Fatalf("Ask() error = %v, want %v", err, tc.want)
			}
		})
	}
}
