package llm

import (
	"cmp"
	"reflect"
	"slices"
	"time"

	"github.com/sokool/ion"
)

// Agent is a model set up for a job: who it is, which tools it may use and how
// far it may go. It keeps no conversation, see Chat for that.
type Agent struct {
	Model       string // "vendor/model", for example "openai/gpt-5.2"
	Instruction string
	Tools       *Tools
	Steps       int           // model calls allowed per Ask, 10 when zero
	Cache       time.Duration // how long replies to identical prompts are reused
	Options     ion.Meta      // vendor specific request fields
}

// Ask sends text to the model and returns its answer as OUT, a string or a
// struct. A struct binds the model to answer in its shape.
func (a Agent) Ask[OUT any](ctx ion.Context, text string) (OUT, error) {
	var out, none OUT
	question, err := NewMessage(RoleUser, text)
	if err != nil {
		return none, err
	}
	p, err := a.prompt(reflect.TypeFor[OUT](), ion.UUID())
	if err != nil {
		return none, err
	}
	p.History = []Message{question}
	answer, err := a.run(ctx, p, nil)
	if err != nil {
		return none, err
	}
	if err := answer.decode(&out); err != nil {
		return none, err
	}
	return out, nil
}

// prompt builds the request, still without history, for an answer of type out.
func (a Agent) prompt(out reflect.Type, session string) (Prompt, error) {
	p := Prompt{
		Model:       a.Model,
		Instruction: a.Instruction,
		Session:     session,
		Tools:       a.Tools.describe(),
		Options:     a.Options,
	}
	if out.Kind() == reflect.String {
		return p, nil
	}
	s, err := schema{out}.JSON()
	if err != nil {
		return Prompt{}, err
	}
	p.Schema = s
	return p, nil
}

// run asks the model and runs the tools it requests until it answers without
// asking for more. save, when set, receives the history after every round.
func (a Agent) run(ctx ion.Context, p Prompt, save func([]Message) error) (Message, error) {
	steps := cmp.Or(a.Steps, 10)
	for range steps {
		m, err := a.complete(ctx, p)
		if err != nil {
			return Message{}, err
		}
		m.invocations = slices.Clone(m.invocations)
		for i := range m.invocations {
			a.Tools.run(ctx, &m.invocations[i])
		}
		p.History = append(p.History, m)
		if save != nil {
			if err := save(p.History); err != nil {
				return Message{}, err
			}
		}
		if len(m.invocations) == 0 {
			return m, nil
		}
	}
	return Message{}, ErrSteps.New("after %d calls", steps)
}

// complete returns the next turn, reusing a cached one when a.Cache allows it.
// Expiry is kept with the reply because not every Store honours a ttl.
func (a Agent) complete(ctx ion.Context, p Prompt) (Message, error) {
	if a.Cache <= 0 {
		return Vendors.Complete(ctx, p)
	}
	digest, err := p.digest()
	if err != nil {
		return Message{}, err
	}
	key := "llm:reply:" + digest
	var cached struct {
		Expires time.Time
		Reply   Message
	}
	if ion.Get(ctx, key, &cached) > 0 && time.Now().Before(cached.Expires) {
		cached.Reply.id = ion.UUID()
		cached.Reply.SetUsage(0, 0, 0)
		return cached.Reply, nil
	}
	m, err := Vendors.Complete(ctx, p)
	if err != nil {
		return Message{}, err
	}
	cached.Expires, cached.Reply = time.Now().Add(a.Cache), m
	ion.Set(ctx, key, cached, a.Cache)
	return m, nil
}
