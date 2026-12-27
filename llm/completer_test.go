package llm_test

import (
	"testing"

	"github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

// script is a Completer replying with prepared turns, then failing with err.
type script struct {
	replies []Message
	err     error
	prompts []Prompt
}

func (s *script) Complete(_ ion.Context, p Prompt) (Message, error) {
	s.prompts = append(s.prompts, p)
	if len(s.replies) == 0 {
		return Message{}, s.err
	}
	m := s.replies[0]
	s.replies = s.replies[1:]
	return m, nil
}

// model registers s under a fresh vendor name and returns a model of it.
func (s *script) model() string {
	name := "test-" + ion.UUID()
	Vendors.Use(name, s)
	return name + "/model"
}

// say returns an assistant turn with text and the tools it asks for.
func say(t *testing.T, text string, inv ...Invocation) Message {
	t.Helper()
	m, err := NewMessage(RoleAssistant, text, inv...)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// invoke returns a request to run the tool name.
func invoke(t *testing.T, name, input string) Invocation {
	t.Helper()
	i, err := NewInvocation("call-"+name, name, ion.JSON(input))
	if err != nil {
		t.Fatal(err)
	}
	return i
}

type City struct {
	Name string `json:"name" jsonschema_description:"city name"`
}

type Forecast struct {
	Celsius int `json:"celsius"`
}
