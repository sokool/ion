package llm

import (
	"encoding/json"
	"reflect"

	"github.com/sokool/ion"
)

// Message is one turn of a conversation. It is an entity, so filling it in does
// not change its identity.
type Message struct {
	id          string
	role        Role
	text        string
	invocations []Invocation
	usage       struct{ input, cached, output int }
	native      ion.JSON
}

// NewMessage returns a turn of role. A user turn needs text and cannot carry
// invocations. An assistant turn may be empty, for example before it asks for
// tools.
func NewMessage(role Role, text string, inv ...Invocation) (Message, error) {
	if role != RoleUser && role != RoleAssistant {
		return Message{}, ErrMessage.New("unknown role %q", role)
	}
	if role == RoleUser && text == "" {
		return Message{}, ErrMessage.New("text is required")
	}
	if role == RoleUser && len(inv) > 0 {
		return Message{}, ErrMessage.New("user cannot invoke tools")
	}
	return Message{id: ion.UUID(), role: role, text: text, invocations: inv}, nil
}

// ID returns the identity of the message.
func (m Message) ID() string { return m.id }

// Role returns the author of the message.
func (m Message) Role() Role { return m.role }

// Text returns what was said.
func (m Message) Text() string { return m.text }

// Invocations returns the tools the turn asked for. The slice is shared and must
// not be modified.
func (m Message) Invocations() []Invocation { return m.invocations }

// Usage returns the tokens the turn cost. input includes the cached tokens and
// output includes the reasoning ones.
func (m Message) Usage() (input, cached, output int) {
	return m.usage.input, m.usage.cached, m.usage.output
}

// Native returns the vendor's own representation of an assistant turn, empty
// when there is none. It must not be modified.
func (m Message) Native() ion.JSON { return m.native }

// SetUsage assigns the token counts, see Usage.
func (m *Message) SetUsage(input, cached, output int) {
	m.usage.input, m.usage.cached, m.usage.output = input, cached, output
}

// SetNative assigns the vendor's own representation of the turn. Adapters send
// it back unchanged, which keeps reasoning intact between tool calls.
func (m *Message) SetNative(data ion.JSON) { m.native = data }

// decode stores the text of m in the string or struct v points to.
func (m Message) decode(v any) error {
	target := reflect.ValueOf(v).Elem()
	if target.Kind() == reflect.String {
		target.SetString(m.text)
		return nil
	}
	if err := json.Unmarshal([]byte(m.text), v); err != nil {
		return ErrLLM.New("answer does not match %s %w", target.Type(), err)
	}
	return nil
}

func (m Message) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID          string       `json:"id"`
		Role        Role         `json:"role"`
		Text        string       `json:"text,omitempty"`
		Invocations []Invocation `json:"invocations,omitempty"`
		Input       int          `json:"inputTokens,omitempty"`
		Cached      int          `json:"cachedTokens,omitempty"`
		Output      int          `json:"outputTokens,omitempty"`
		Native      ion.JSON     `json:"native,omitempty"`
	}{
		ID: m.id, Role: m.role, Text: m.text, Invocations: m.invocations,
		Input: m.usage.input, Cached: m.usage.cached, Output: m.usage.output,
		Native: m.native,
	})
}

func (m *Message) UnmarshalJSON(b []byte) error {
	var raw struct {
		ID          string       `json:"id"`
		Role        Role         `json:"role"`
		Text        string       `json:"text"`
		Invocations []Invocation `json:"invocations"`
		Input       int          `json:"inputTokens"`
		Cached      int          `json:"cachedTokens"`
		Output      int          `json:"outputTokens"`
		Native      ion.JSON     `json:"native"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return ErrMessage.New("decode %w", err)
	}
	msg, err := NewMessage(raw.Role, raw.Text, raw.Invocations...)
	if err != nil {
		return err
	}
	if raw.ID != "" {
		msg.id = raw.ID
	}
	msg.SetUsage(raw.Input, raw.Cached, raw.Output)
	msg.SetNative(raw.Native)
	*m = msg
	return nil
}

// ErrMessage classifies errors of Message.
var ErrMessage = ErrLLM.New("message")
