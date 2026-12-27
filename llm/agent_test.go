package llm_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

func TestAgent_Ask(t *testing.T) {
	ask := invoke(t, "missing", `{}`)
	cases := map[string]struct {
		question string
		replies  []Message
		fail     error
		steps    int
		want     string
		wantErr  error
	}{
		"returns the answer": {
			question: "hi",
			replies:  []Message{say(t, "hello")},
			want:     "hello",
		},
		"answers after a tool round": {
			question: "hi",
			replies:  []Message{say(t, "checking", ask), say(t, "done")},
			want:     "done",
		},
		"stops at the step limit": {
			question: "hi",
			replies:  []Message{say(t, "", ask), say(t, "", ask), say(t, "late")},
			steps:    2,
			wantErr:  ErrSteps,
		},
		"reports a truncated answer": {
			question: "hi",
			fail:     ErrTruncated.New("max tokens"),
			wantErr:  ErrTruncated,
		},
		"requires a question": {
			wantErr: ErrMessage,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			vendor := &script{replies: tc.replies, err: tc.fail}
			agent := Agent{Model: vendor.model(), Steps: tc.steps}

			got, err := agent.Ask[string](context.Background(), tc.question)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Ask() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("Ask() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAgent_Ask_struct(t *testing.T) {
	cases := map[string]struct {
		answer  string
		want    Forecast
		wantErr error
	}{
		"decodes the answer":      {answer: `{"celsius":4}`, want: Forecast{Celsius: 4}},
		"rejects text around it":  {answer: `sure: {"celsius":4}`, wantErr: ErrLLM},
		"rejects a wrong type":    {answer: `{"celsius":"cold"}`, wantErr: ErrLLM},
		"rejects an empty answer": {answer: ``, wantErr: ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			vendor := &script{replies: []Message{say(t, tc.answer)}}
			agent := Agent{Model: vendor.model()}

			got, err := agent.Ask[Forecast](context.Background(), "weather")
			if !errors.Is(err, tc.wantErr) || got != tc.want {
				t.Fatalf("Ask() = %v, %v, want %v, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestAgent_Ask_schema(t *testing.T) {
	type Order struct {
		City     City     `json:"city"`
		Currency string   `json:"currency" jsonschema:"enum=PLN,enum=EUR"`
		Notes    []string `json:"notes,omitempty"`
	}
	vendor := &script{replies: []Message{say(t, `{}`)}}
	agent := Agent{Model: vendor.model()}

	if _, err := agent.Ask[Order](context.Background(), "order"); err != nil {
		t.Fatal(err)
	}
	got := vendor.prompts[0].Schema
	want := map[string]string{
		"type":                                 "object",
		"required":                             `["city","currency"]`,
		"additionalProperties":                 "false",
		"properties.city.type":                 "object",
		"properties.city.properties.name":      `{"type":"string","description":"city name"}`,
		"properties.currency.enum":             `["PLN","EUR"]`,
		"properties.notes.items.type":          "string",
		"properties.city.required":             `["name"]`,
		"properties.city.additionalProperties": "false",
	}
	for path, value := range want {
		if got.Text(path) != value {
			t.Errorf("schema %s = %s, want %s in %s", path, got.Text(path), value, got)
		}
	}
	if got.Has("$schema") || got.Has("definitions") {
		t.Errorf("schema has references: %s", got)
	}
}

func TestAgent_Ask_output(t *testing.T) {
	vendor := &script{replies: []Message{say(t, "4")}}
	agent := Agent{Model: vendor.model()}

	if _, err := agent.Ask[int](context.Background(), "hi"); !errors.Is(err, ErrLLM) {
		t.Fatalf("Ask[int]() error = %v, want %v", err, ErrLLM)
	}
}

func TestAgent_Ask_cache(t *testing.T) {
	cases := map[string]struct {
		cache time.Duration
		want  int
	}{
		"calls the model each time": {want: 2},
		"reuses the reply":          {cache: time.Minute, want: 1},
		"forgets an expired reply":  {cache: time.Nanosecond, want: 2},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			vendor := &script{replies: []Message{say(t, "a"), say(t, "a")}}
			agent := Agent{Model: vendor.model(), Cache: tc.cache}

			for range 2 {
				got, err := agent.Ask[string](context.Background(), "hi")
				if err != nil || got != "a" {
					t.Fatalf("Ask() = %q, %v", got, err)
				}
			}
			if got := len(vendor.prompts); got != tc.want {
				t.Fatalf("model calls = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAgent_Ask_cacheFollowsToolResults(t *testing.T) {
	degrees := 0
	var tools Tools
	tools.Use("weather", "forecast", func(ion.Context, City) (Forecast, error) {
		degrees++
		return Forecast{Celsius: degrees}, nil
	})
	ask := say(t, "", invoke(t, "weather", `{"name":"Gdansk"}`))
	vendor := &script{replies: []Message{ask, say(t, "cold"), say(t, "warm")}}
	agent := Agent{Model: vendor.model(), Tools: &tools, Cache: time.Minute}

	var got []string
	for range 2 {
		answer, err := agent.Ask[string](context.Background(), "weather")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, answer)
	}
	if want := []string{"cold", "warm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("answers = %v, want %v", got, want)
	}
}
