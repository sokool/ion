package anthropic

import (
	"path"
	"strings"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

// completer translates between llm and the Messages API.
type completer struct{ api *API }

func (c completer) Complete(ctx Context, p Prompt) (Message, error) {
	endpoint := path.Join("/", c.api.URL.Path, "v1/messages")
	res, err := c.api.Endpoint(endpoint).
		Header("anthropic-version", "2023-06-01").
		Context(ctx).
		Post(c.request(p))
	if err != nil {
		return Message{}, err
	}
	return c.reply(res)
}

func (c completer) request(p Prompt) Meta {
	var messages []Meta
	for _, m := range p.History {
		messages = append(messages, c.turns(m)...)
	}
	body := Meta{"model": p.Model, "max_tokens": 16000, "messages": messages}
	if p.Instruction != "" {
		body["system"] = p.Instruction
	}
	var tools []Meta
	for _, t := range p.Tools {
		tools = append(tools, Meta{
			"name":         t.Name,
			"description":  t.Description,
			"input_schema": t.Input,
		})
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}
	if len(p.Schema) > 0 {
		format := Meta{"type": "json_schema", "schema": p.Schema}
		body["output_config"] = Meta{"format": format}
	}
	return p.Extend(body)
}

// turns translates one turn into messages. The results of the tools a turn asked
// for go back in a user message that follows it.
func (c completer) turns(m Message) []Meta {
	if m.Role() == RoleUser {
		return []Meta{{"role": "user", "content": m.Text()}}
	}
	var turns []Meta
	if content := c.content(m); len(content) > 0 {
		turns = append(turns, Meta{"role": "assistant", "content": content})
	}
	var results []Meta
	for _, i := range m.Invocations() {
		results = append(results, Meta{
			"type":        "tool_result",
			"tool_use_id": i.ID(),
			"content":     string(i.Output()),
			"is_error":    i.Failed(),
		})
	}
	if len(results) > 0 {
		turns = append(turns, Meta{"role": "user", "content": results})
	}
	return turns
}

// content returns what the model said, as the vendor sent it when that is known.
func (c completer) content(m Message) []any {
	var blocks []any
	for block := range m.Native().Each() {
		blocks = append(blocks, block)
	}
	if len(blocks) > 0 {
		return blocks
	}
	if m.Text() != "" {
		blocks = append(blocks, Meta{"type": "text", "text": m.Text()})
	}
	for _, i := range m.Invocations() {
		blocks = append(blocks, Meta{
			"type":  "tool_use",
			"id":    i.ID(),
			"name":  i.Name(),
			"input": i.Input(),
		})
	}
	return blocks
}

// reply turns a response into an assistant turn.
func (c completer) reply(res JSON) (Message, error) {
	switch reason := res.Text("stop_reason"); reason {
	case "end_turn", "tool_use", "stop_sequence":
	case "max_tokens", "model_context_window_exceeded":
		return Message{}, ErrTruncated.New("%s", reason)
	case "refusal":
		return Message{}, ErrRefused.New("%s", reason)
	default:
		return Message{}, ErrLLM.New("unexpected stop reason %q", reason)
	}
	var text strings.Builder
	var calls []Invocation
	for block := range res.Each("content") {
		switch block.Text("type") {
		case "text":
			text.WriteString(block.Text("text"))
		case "tool_use":
			id, name := block.Text("id"), block.Text("name")
			call, err := NewInvocation(id, name, block.Select("input"))
			if err != nil {
				return Message{}, err
			}
			calls = append(calls, call)
		}
	}
	m, err := NewMessage(RoleAssistant, text.String(), calls...)
	if err != nil {
		return Message{}, err
	}
	cached := res.Int("usage.cache_read_input_tokens")
	written := res.Int("usage.cache_creation_input_tokens")
	input := res.Int("usage.input_tokens") + cached + written
	m.SetUsage(input, cached, res.Int("usage.output_tokens"))
	m.SetNative(res.Select("content"))
	return m, nil
}
