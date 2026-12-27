package llm_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

func TestNewMessage(t *testing.T) {
	call := invoke(t, "weather", ``)
	cases := map[string]struct {
		role    Role
		text    string
		inv     []Invocation
		wantErr error
	}{
		"user text":                   {role: RoleUser, text: "hi"},
		"assistant asking for a tool": {role: RoleAssistant, inv: []Invocation{call}},
		"empty user text":             {role: RoleUser, wantErr: ErrMessage},
		"user invoking a tool": {
			role:    RoleUser,
			text:    "hi",
			inv:     []Invocation{call},
			wantErr: ErrMessage,
		},
		"unknown role": {role: "system", text: "hi", wantErr: ErrMessage},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m, err := NewMessage(tc.role, tc.text, tc.inv...)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewMessage() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && m.ID() == "" {
				t.Fatal("ID() is empty")
			}
		})
	}
}

func TestMessage_UnmarshalJSON(t *testing.T) {
	cases := map[string]struct {
		json    string
		wantErr error
	}{
		"restores an assistant turn": {
			json: `{"id":"1","role":"assistant","text":"x","invocations":[{"id":"c","name":"n",` +
				`"input":{"a":1},"output":{"b":2},"failed":true}],"inputTokens":3,` +
				`"cachedTokens":2,"outputTokens":1,"native":[{"type":"reasoning"}]}`,
		},
		"restores a user turn": {json: `{"id":"2","role":"user","text":"hi"}`},
		"rejects null":         {json: `null`, wantErr: ErrMessage},
		"rejects a bad call":   {json: `{"role":"assistant","invocations":[{}]}`, wantErr: ErrLLM},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var m Message
			err := json.Unmarshal([]byte(tc.json), &m)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Unmarshal() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			got, err := json.Marshal(m)
			if err != nil || string(got) != tc.json {
				t.Fatalf("Marshal() = %s, %v, want %s", got, err, tc.json)
			}
		})
	}
}

func TestMessage_SetUsage(t *testing.T) {
	m := say(t, "x")
	m.SetUsage(3, 2, 1)
	m.SetNative(ion.JSON(`[]`))

	if input, cached, output := m.Usage(); input != 3 || cached != 2 || output != 1 {
		t.Fatalf("Usage() = %d, %d, %d", input, cached, output)
	}
}

func TestNewInvocation(t *testing.T) {
	cases := map[string]struct {
		id, name, input string
		want            string
		wantErr         error
	}{
		"keeps the arguments":  {id: "c", name: "n", input: `{"a":1}`, want: `{"a":1}`},
		"defaults to none":     {id: "c", name: "n", want: `{}`},
		"requires an id":       {name: "n", wantErr: ErrInvocation},
		"requires a name":      {id: "c", wantErr: ErrInvocation},
		"rejects invalid json": {id: "c", name: "n", input: `{`, wantErr: ErrInvocation},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			i, err := NewInvocation(tc.id, tc.name, ion.JSON(tc.input))
			if !errors.Is(err, tc.wantErr) || string(i.Input()) != tc.want {
				t.Fatalf("NewInvocation() = %s, %v, want %s", i.Input(), err, tc.want)
			}
		})
	}
}
