package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

func TestVendors_Complete(t *testing.T) {
	vendor := &script{replies: []Message{say(t, "hi")}}
	registered := vendor.model()
	cases := map[string]struct {
		model   string
		want    string
		wantErr error
	}{
		"strips the vendor":    {model: registered, want: "model"},
		"needs a vendor":       {model: "model", wantErr: ErrLLM},
		"needs a model":        {model: "openai/", wantErr: ErrLLM},
		"needs a known vendor": {model: "nobody/model", wantErr: ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Vendors.Complete(context.Background(), Prompt{Model: tc.model})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Complete() error = %v, want %v", err, tc.wantErr)
			}
			if tc.want != "" && vendor.prompts[0].Model != tc.want {
				t.Fatalf("Model = %q, want %q", vendor.prompts[0].Model, tc.want)
			}
		})
	}
}

func TestPrompt_Extend(t *testing.T) {
	p := Prompt{Options: ion.Meta{
		"output_config": ion.Meta{"effort": "low"},
		"temperature":   1,
	}}
	body := ion.Meta{"output_config": ion.Meta{"format": "json"}, "temperature": 0}

	got := p.Extend(body).JSON()
	want := `{"output_config":{"effort":"low","format":"json"},"temperature":1}`
	if string(got) != want {
		t.Fatalf("Extend() = %s, want %s", got, want)
	}
}
