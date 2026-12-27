package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

func TestTools_Use(t *testing.T) {
	var tools Tools
	tools.Use("weather", "forecast", func(_ ion.Context, c City) (Forecast, error) {
		if c.Name == "nowhere" {
			return Forecast{}, errors.New("no such city")
		}
		return Forecast{Celsius: len(c.Name)}, nil
	})

	cases := map[string]struct {
		tool, input string
		want        string
		failed      bool
	}{
		"passes typed arguments": {
			tool:  "weather",
			input: `{"name":"Gdansk"}`,
			want:  `{"celsius":6}`,
		},
		"reports a function error": {
			tool:   "weather",
			input:  `{"name":"nowhere"}`,
			want:   `{"error":"no such city"}`,
			failed: true,
		},
		"reports wrong arguments": {
			tool:   "weather",
			input:  `{"name":1}`,
			failed: true,
		},
		"reports an unknown tool": {
			tool:   "refund",
			input:  `{}`,
			want:   `{"error":"llm:tool: unknown tool refund"}`,
			failed: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ask := say(t, "", invoke(t, tc.tool, tc.input))
			vendor := &script{replies: []Message{ask, say(t, "done")}}
			agent := Agent{Model: vendor.model(), Tools: &tools}

			if _, err := agent.Ask[string](context.Background(), "go"); err != nil {
				t.Fatal(err)
			}
			got := vendor.prompts[1].History[1].Invocations()[0]
			if got.Failed() != tc.failed {
				t.Fatalf("Failed() = %v, output %s", got.Failed(), got.Output())
			}
			if tc.want != "" && got.Output().String() != tc.want {
				t.Fatalf("Output() = %s, want %s", got.Output(), tc.want)
			}
		})
	}
}

func TestTools_Use_describes(t *testing.T) {
	var tools Tools
	tools.Use("weather", "forecast", func(ion.Context, City) (string, error) { return "", nil })
	vendor := &script{replies: []Message{say(t, "done")}}
	agent := Agent{Model: vendor.model(), Tools: &tools}

	if _, err := agent.Ask[string](context.Background(), "go"); err != nil {
		t.Fatal(err)
	}
	got := vendor.prompts[0].Tools
	if len(got) != 1 || got[0].Name != "weather" || got[0].Description != "forecast" {
		t.Fatalf("Tools = %v", got)
	}
	if got[0].Input.Text("properties.name.type") != "string" {
		t.Fatalf("Input = %s", got[0].Input)
	}
}

func TestTools_Use_panics(t *testing.T) {
	city := func(ion.Context, City) (string, error) { return "", nil }
	text := func(ion.Context, string) (string, error) { return "", nil }
	cases := map[string]func(*Tools){
		"on an empty name":      func(s *Tools) { s.Use("", "", city) },
		"on a duplicate name":   func(s *Tools) { s.Use("a", "", city).Use("a", "", city) },
		"on a non struct input": func(s *Tools) { s.Use("a", "", text) },
	}
	for name, register := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("Use() did not panic")
				}
			}()
			register(&Tools{})
		})
	}
}
