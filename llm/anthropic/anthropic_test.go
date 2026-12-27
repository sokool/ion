package anthropic_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sokool/ion"
	"github.com/sokool/ion/llm"
	. "github.com/sokool/ion/llm/anthropic"
)

// server answers requests to host with replies, in order, and records them.
type server struct {
	replies []string
	bodies  []ion.JSON
	paths   []string
	headers []http.Header
}

func (s *server) serve(t *testing.T, host string) *ion.API {
	t.Helper()
	ion.Endpoints.Handler(func(r *http.Request, w *httptest.ResponseRecorder) {
		body, _ := io.ReadAll(r.Body)
		s.bodies = append(s.bodies, body)
		s.paths = append(s.paths, r.URL.Path)
		s.headers = append(s.headers, r.Header)
		w.WriteString(s.replies[0])
		s.replies = s.replies[1:]
	}, host)
	t.Cleanup(func() { delete(ion.Endpoints, host) })
	api, err := ion.APIFromURL("https://x-api-key:key@%s", host)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

type City struct {
	Name string `json:"name"`
}

type Forecast struct {
	Celsius int `json:"celsius"`
}

func TestNewCompleter(t *testing.T) {
	s := server{replies: []string{
		`{"stop_reason":"tool_use","content":[
			{"type":"thinking","thinking":"","signature":"sig"},
			{"type":"tool_use","id":"c1","name":"weather","input":{"name":"Gdansk"}}]}`,
		`{"stop_reason":"end_turn","content":[{"type":"text","text":"{\"celsius\":4}"}],
		  "usage":{"input_tokens":1,"cache_read_input_tokens":2,"output_tokens":3}}`,
	}}
	vendor := "anthropic-" + ion.UUID()
	llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "anthropic.test")))
	var tools llm.Tools
	tools.Use("weather", "forecast", func(ion.Context, City) (string, error) {
		return "", errors.New("offline")
	})
	agent := llm.Agent{
		Model:       vendor + "/claude",
		Instruction: "be brief",
		Tools:       &tools,
		Options:     ion.Meta{"max_tokens": 100, "output_config": ion.Meta{"effort": "low"}},
	}

	got, err := agent.Ask[Forecast](context.Background(), "weather?")
	if err != nil || got.Celsius != 4 {
		t.Fatalf("Ask() = %v, %v", got, err)
	}
	// Endpoint keeps header names as given, so they are read without Get
	if s.paths[0] != "/v1/messages" || len(s.headers[0]["anthropic-version"]) != 1 {
		t.Fatalf("request to %s with %v", s.paths[0], s.headers[0])
	}
	sent := map[string]string{
		"model":              "claude",
		"system":             "be brief",
		"max_tokens":         "100",
		"messages.0.content": "weather?",
		"tools.0.input_schema.properties.name.type": "string",
		"output_config.format.type":                 "json_schema",
		"output_config.effort":                      "low",
	}
	for path, want := range sent {
		if got := s.bodies[0].Text(path); got != want {
			t.Errorf("first request %s = %s, want %s", path, got, want)
		}
	}
	replayed := map[string]string{
		"messages.1.content.0.signature":   "sig",
		"messages.1.content.1.id":          "c1",
		"messages.2.role":                  "user",
		"messages.2.content.0.type":        "tool_result",
		"messages.2.content.0.tool_use_id": "c1",
		"messages.2.content.0.content":     `{"error":"offline"}`,
		"messages.2.content.0.is_error":    "true",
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
		"cut off by the token limit": {`{"stop_reason":"max_tokens"}`, llm.ErrTruncated},
		"refused by the model":       {`{"stop_reason":"refusal"}`, llm.ErrRefused},
		"paused turn":                {`{"stop_reason":"pause_turn"}`, llm.ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := server{replies: []string{tc.reply}}
			vendor := "anthropic-" + ion.UUID()
			llm.Vendors.Use(vendor, NewCompleter(s.serve(t, "anthropic-errors.test")))
			agent := llm.Agent{Model: vendor + "/claude"}

			_, err := agent.Ask[string](context.Background(), "hi")
			if !errors.Is(err, tc.want) {
				t.Fatalf("Ask() error = %v, want %v", err, tc.want)
			}
		})
	}
}
