package llm

import (
	"encoding/json"

	"github.com/sokool/ion"
)

// Invocation is one use of a tool: the model's request and, once the tool ran,
// its result.
type Invocation struct {
	id, name      string
	input, output ion.JSON
	failed        bool
}

// NewInvocation returns a model's request to run the tool name with input, which
// must be valid JSON. Empty input means no arguments.
func NewInvocation(id, name string, input ion.JSON) (Invocation, error) {
	if id == "" || name == "" {
		return Invocation{}, ErrInvocation.New("id and name are required")
	}
	if len(input) == 0 {
		input = ion.JSON("{}")
	}
	if !json.Valid(input) {
		return Invocation{}, ErrInvocation.New("input of %s is not valid json", name)
	}
	return Invocation{id: id, name: name, input: input}, nil
}

// ID returns the identifier the model gave the request.
func (i Invocation) ID() string { return i.id }

// Name returns the name of the requested tool.
func (i Invocation) Name() string { return i.name }

// Input returns the arguments chosen by the model. It must not be modified.
func (i Invocation) Input() ion.JSON { return i.input }

// Output returns the result of the tool, empty before it ran. When Failed, it
// describes the error. It must not be modified.
func (i Invocation) Output() ion.JSON { return i.output }

// Failed reports whether the tool ended with an error.
func (i Invocation) Failed() bool { return i.failed }

// finish records the outcome of running the tool.
func (i *Invocation) finish(output ion.JSON, err error) {
	if err == nil {
		i.output, i.failed = output, false
		return
	}
	i.output, i.failed = ion.Meta{"error": err.Error()}.JSON(), true
}

func (i Invocation) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID     string   `json:"id"`
		Name   string   `json:"name"`
		Input  ion.JSON `json:"input"`
		Output ion.JSON `json:"output,omitempty"`
		Failed bool     `json:"failed,omitempty"`
	}{ID: i.id, Name: i.name, Input: i.input, Output: i.output, Failed: i.failed})
}

func (i *Invocation) UnmarshalJSON(b []byte) error {
	var raw struct {
		ID     string   `json:"id"`
		Name   string   `json:"name"`
		Input  ion.JSON `json:"input"`
		Output ion.JSON `json:"output"`
		Failed bool     `json:"failed"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return ErrInvocation.New("decode %w", err)
	}
	inv, err := NewInvocation(raw.ID, raw.Name, raw.Input)
	if err != nil {
		return err
	}
	inv.output, inv.failed = raw.Output, raw.Failed
	*i = inv
	return nil
}

// ErrInvocation classifies errors of Invocation.
var ErrInvocation = ErrLLM.New("invocation")
