package google_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sokool/ion"
	"github.com/sokool/ion/llm"
	. "github.com/sokool/ion/llm/google"
)

// server answers requests to host with replies, in order, and records them.
type server struct {
	replies []string
	bodies  []ion.JSON
	paths   []string
}

func (s *server) serve(t *testing.T, host string) *ion.API {
	t.Helper()
	ion.Endpoints.Handler(func(r *http.Request, w *httptest.ResponseRecorder) {
		body, _ := io.ReadAll(r.Body)
		s.bodies = append(s.bodies, body)
		s.paths = append(s.paths, r.URL.Path)
		w.WriteString(s.replies[0])
		s.replies = s.replies[1:]
	}, host)
	t.Cleanup(func() { delete(ion.Endpoints, host) })
	api, err := ion.APIFromURL("https://x-goog-api-key:key@%s", host)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

type Address struct {
	City string `json:"city"`
}

type Query struct {
	Where []Address `json:"where"`
}

func TestNewCompleter(t *testing.T) {
	s := server{replies: []string{
		`{"status":"requires_action","steps":[
			{"type":"thought","signature":"sig"},
			{"type":"function_call","id":"c1","name":"weather",
			 "arguments":{"where":[{"city":"Gdansk"}]}}]}`,
		`{"status":"completed","steps":[
			{"type":"model_output","content":[{"type":"text","text":"4 degrees"}]}],
		  "usage":{"total_input_tokens":1,"total_output_tokens":2,"total_thought_tokens":3}}`,
	}}
	vendor := "google-" + ion.UUID()
	llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "google.test")))
	var tools llm.Tools
	tools.Use("weather", "forecast", func(_ ion.Context, q Query) (string, error) {
		return q.Where[0].City, nil
	})
	agent := llm.Agent{Model: vendor + "/gemini", Instruction: "be brief", Tools: &tools}

	got, err := agent.Ask[string](context.Background(), "weather?")
	if err != nil || got != "4 degrees" {
		t.Fatalf("Ask() = %q, %v", got, err)
	}
	if s.paths[0] != "/v1beta/interactions" {
		t.Fatalf("request to %s", s.paths[0])
	}
	sent := map[string]string{
		"model":                  "gemini",
		"system_instruction":     "be brief",
		"store":                  "false",
		"input.0.type":           "user_input",
		"input.0.content.0.text": "weather?",
		"tools.0.parameters.properties.where.items.properties.city.type": "string",
		"tools.0.parameters.additionalProperties":                        "",
		"tools.0.parameters.properties.where.items.additionalProperties": "",
	}
	for path, want := range sent {
		if got := s.bodies[0].Text(path); got != want {
			t.Errorf("first request %s = %s, want %s", path, got, want)
		}
	}
	replayed := map[string]string{
		"input.1.signature": "sig",
		"input.2.type":      "function_call",
		"input.3.type":      "function_result",
		"input.3.call_id":   "c1",
		"input.3.result":    `"Gdansk"`,
		"input.3.is_error":  "false",
	}
	for path, want := range replayed {
		if got := s.bodies[1].Text(path); got != want {
			t.Errorf("second request %s = %s, want %s", path, got, want)
		}
	}
}

func TestNewCompleter_errors(t *testing.T) {
	cases := map[string]struct {
		reply string
		want  error
	}{
		"cut off by the token limit": {`{"status":"incomplete"}`, llm.ErrTruncated},
		"failed interaction":         {`{"status":"failed"}`, llm.ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := server{replies: []string{tc.reply}}
			vendor := "google-" + ion.UUID()
			llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "google-errors.test")))
			agent := llm.Agent{Model: vendor + "/gemini"}

			_, err := agent.Ask[string](context.Background(), "hi")
			if !errors.Is(err, tc.want) {
				t.Fatalf("Ask() error = %v, want %v", err, tc.want)
			}
		})
	}
}
