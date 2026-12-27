package llm

import (
	"encoding/json"
	"reflect"

	"github.com/sokool/ion"
)

// Tools is a set of Go functions a model may ask to run. The zero value is an
// empty set. Register every tool before the first Ask.
type Tools struct {
	list []Tool
	runs map[string]func(ion.Context, ion.JSON) (ion.JSON, error)
}

// Use adds fn as the tool name. The model learns the arguments from the fields
// of IN, which must be a struct, and receives OUT encoded as JSON. An error of
// fn is reported back to the model. Use panics on an invalid or duplicate
// registration.
func (t *Tools) Use[IN, OUT any](name, desc string, fn func(ion.Context, IN) (OUT, error)) *Tools {
	if name == "" || fn == nil {
		panic("llm.Tools.Use: name and function are required")
	}
	if _, found := t.runs[name]; found {
		panic("llm.Tools.Use: tool already registered " + name)
	}
	input, err := schema{reflect.TypeFor[IN]()}.JSON()
	if err != nil {
		panic("llm.Tools.Use: " + err.Error())
	}
	if t.runs == nil {
		t.runs = make(map[string]func(ion.Context, ion.JSON) (ion.JSON, error))
	}
	t.list = append(t.list, Tool{Name: name, Description: desc, Input: input})
	t.runs[name] = func(ctx ion.Context, args ion.JSON) (ion.JSON, error) {
		var in IN
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, ErrTool.New("arguments of %s %w", name, err)
		}
		out, err := fn(ctx, in)
		if err != nil {
			return nil, err
		}
		return json.Marshal(out)
	}
	return t
}

// describe returns what a model is told about the tools. A nil set has none.
func (t *Tools) describe() []Tool {
	if t == nil {
		return nil
	}
	return t.list
}

// run executes the tool i asks for and records the outcome in i.
func (t *Tools) run(ctx ion.Context, i *Invocation) {
	if t == nil || t.runs[i.name] == nil {
		i.finish(nil, ErrTool.New("unknown tool %s", i.name))
		return
	}
	i.finish(t.runs[i.name](ctx, i.input))
}

// ErrTool classifies errors of Tools.
var ErrTool = ErrLLM.New("tool")
