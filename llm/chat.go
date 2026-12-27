package llm

import (
	"context"
	"reflect"

	"github.com/sokool/ion"
)

// Chat is a conversation with an Agent, kept in ion.Cache under its id. Asks of
// one conversation must not run concurrently.
type Chat struct {
	agent Agent
	id    string
}

// Chat returns the conversation id. It begins with its first Ask.
func (a Agent) Chat(id string) *Chat {
	return &Chat{agent: a, id: id}
}

// Ask adds text to the conversation and answers like Agent.Ask. The history is
// saved after every round, so tools that ran are remembered even when a later
// round fails.
func (c *Chat) Ask[OUT any](ctx ion.Context, text string) (OUT, error) {
	var out, none OUT
	if c.id == "" {
		return none, ErrChat.New("id is required")
	}
	question, err := NewMessage(RoleUser, text)
	if err != nil {
		return none, err
	}
	p, err := c.agent.prompt(reflect.TypeFor[OUT](), c.id)
	if err != nil {
		return none, err
	}
	// vendors bind their own blocks to the model, the instruction and the tools
	bound := Prompt{Model: p.Model, Instruction: p.Instruction, Tools: p.Tools}
	scope, err := bound.digest()
	if err != nil {
		return none, err
	}
	history, err := c.history(ctx, scope)
	if err != nil {
		return none, err
	}
	p.History = append(history, question)
	save := func(h []Message) error { return c.save(ctx, scope, h) }
	answer, err := c.agent.run(ctx, p, save)
	if err != nil {
		return none, err
	}
	if err := answer.decode(&out); err != nil {
		return none, err
	}
	return out, nil
}

// history loads the saved conversation. Vendor specific blocks are dropped when
// they were written under another scope, as sending them back may be rejected.
func (c *Chat) history(ctx ion.Context, scope string) ([]Message, error) {
	var saved struct {
		Scope    string
		Messages []Message
	}
	if ion.Get(ctx, "%s", &saved, c.key()) < 0 {
		return nil, ErrChat.New("history of %s not loaded", c.id)
	}
	if saved.Scope == scope {
		return saved.Messages, nil
	}
	for i := range saved.Messages {
		saved.Messages[i].SetNative(nil)
	}
	return saved.Messages, nil
}

// save stores the conversation. It ignores cancellation of ctx because the tools
// recorded in messages already ran.
func (c *Chat) save(ctx ion.Context, scope string, messages []Message) error {
	record := struct {
		Scope    string
		Messages []Message
	}{Scope: scope, Messages: messages}
	if ion.Set(context.WithoutCancel(ctx), c.key(), record) < 0 {
		return ErrChat.New("history of %s not saved", c.id)
	}
	return nil
}

// key is where the conversation lives in ion.Cache.
func (c *Chat) key() string { return "llm:chat:" + c.id }

// ErrChat classifies errors of Chat.
var ErrChat = ErrLLM.New("chat")
