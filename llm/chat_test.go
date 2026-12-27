package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

func TestChat_Ask(t *testing.T) {
	first := say(t, "a")
	first.SetNative(ion.JSON(`[{"type":"reasoning"}]`))

	cases := map[string]struct {
		change      bool
		instruction string
		native      string
	}{
		"sends the history back":                  {native: `[{"type":"reasoning"}]`},
		"drops native blocks of other model":      {change: true},
		"drops native blocks of old instructions": {instruction: "today is Sunday"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			vendor := &script{replies: []Message{first}}
			agent := Agent{Model: vendor.model()}
			id := ion.UUID()
			if _, err := agent.Chat(id).Ask[string](context.Background(), "one"); err != nil {
				t.Fatal(err)
			}
			next := &script{replies: []Message{say(t, "b")}}
			vendor.replies = next.replies
			if tc.change {
				agent.Model, vendor = next.model(), next
			}
			agent.Instruction = tc.instruction

			if _, err := agent.Chat(id).Ask[string](context.Background(), "two"); err != nil {
				t.Fatal(err)
			}
			got := vendor.prompts[len(vendor.prompts)-1]
			if got.Session != id || len(got.History) != 3 {
				t.Fatalf("Session = %q, History = %v", got.Session, got.History)
			}
			if got.History[0].Text() != "one" || got.History[2].Text() != "two" {
				t.Fatalf("History = %v", got.History)
			}
			if native := got.History[1].Native(); string(native) != tc.native {
				t.Fatalf("Native() = %s, want %s", native, tc.native)
			}
		})
	}
}

func TestChat_Ask_keepsFinishedRounds(t *testing.T) {
	ask := say(t, "", invoke(t, "refund", `{}`))
	vendor := &script{replies: []Message{ask}, err: errors.New("unavailable")}
	agent := Agent{Model: vendor.model()}
	chat := agent.Chat(ion.UUID())
	if _, err := chat.Ask[string](context.Background(), "one"); err == nil {
		t.Fatal("Ask() succeeded")
	}
	vendor.replies = []Message{say(t, "done")}

	if _, err := chat.Ask[string](context.Background(), "two"); err != nil {
		t.Fatal(err)
	}
	got := vendor.prompts[len(vendor.prompts)-1].History
	if len(got) != 3 || len(got[1].Invocations()) != 1 {
		t.Fatalf("History = %v", got)
	}
	if got[1].Invocations()[0].Output().IsEmpty() {
		t.Fatal("result of the tool is lost")
	}
}

func TestChat_Ask_requiresID(t *testing.T) {
	_, err := Agent{}.Chat("").Ask[string](context.Background(), "hi")
	if !errors.Is(err, ErrChat) {
		t.Fatalf("Ask() error = %v, want %v", err, ErrChat)
	}
}
