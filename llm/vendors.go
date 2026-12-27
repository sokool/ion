package llm

import (
	"strings"
	"sync"

	"github.com/sokool/ion"
)

// Vendors is the package-wide registry of vendor completers.
var Vendors vendors

type vendors struct{ registry sync.Map }

// Use registers c as the Completer of the vendor name. It panics if c is nil or
// the name is already registered.
func (v *vendors) Use(name string, c Completer) *vendors {
	if c == nil {
		panic("llm.Vendors.Use: nil completer")
	}
	if _, loaded := v.registry.LoadOrStore(name, c); loaded {
		panic("llm.Vendors.Use: vendor already registered " + name)
	}
	return v
}

// Complete sends p to the vendor named by the "vendor/model" form of p.Model and
// counts the tokens it used.
func (v *vendors) Complete(ctx ion.Context, p Prompt) (Message, error) {
	name, model, ok := strings.Cut(p.Model, "/")
	if !ok || name == "" || model == "" {
		return Message{}, ErrLLM.New("model %q must have the form vendor/model", p.Model)
	}
	c, ok := v.registry.Load(name)
	if !ok {
		return Message{}, ErrLLM.New("vendor %q not registered, import it and set its URL", name)
	}
	p.Model = model
	m, err := c.(Completer).Complete(ctx, p)
	if err != nil {
		return Message{}, ErrLLM.New("%s %w", name, err)
	}
	input, cached, output := m.Usage()
	const metric = "llm_tokens{vendor=%q,model=%q,kind=%q}"
	ion.Metrics.Count(metric, input, name, model, "input")
	ion.Metrics.Count(metric, cached, name, model, "cached")
	ion.Metrics.Count(metric, output, name, model, "output")
	return m, nil
}
