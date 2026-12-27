package google

import (
	"path"
	"strings"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

// completer translates between llm and the Interactions API.
type completer struct{ api *API }

func (c completer) Complete(ctx Context, p Prompt) (Message, error) {
	endpoint := path.Join("/", c.api.URL.Path, "v1beta/interactions")
	res, err := c.api.Endpoint(endpoint).Context(ctx).Post(c.request(p))
	if err != nil {
		return Message{}, err
	}
	return c.reply(res)
}

// request builds the body. Nothing is stored by the vendor, so the whole history
// is sent each time, with the signatures of thoughts.
func (c completer) request(p Prompt) Meta {
	var steps []any
	for _, m := range p.History {
		steps = append(steps, c.steps(m)...)
	}
	body := Meta{"model": p.Model, "input": steps, "store": false}
	if p.Instruction != "" {
		body["system_instruction"] = p.Instruction
	}
	var tools []Meta
	for _, t := range p.Tools {
		tools = append(tools, Meta{
			"type":        "function",
			"name":        t.Name,
			"description": t.Description,
			"parameters":  schema{t.Input}.open(),
		})
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}
	if len(p.Schema) > 0 {
		body["response_format"] = Meta{
			"type":      "text",
			"mime_type": "application/json",
			"schema":    p.Schema,
		}
	}
	return p.Extend(body)
}

// steps translates one turn into steps, followed by the results of the tools it
// asked for.
func (c completer) steps(m Message) []any {
	if m.Role() == RoleUser {
		content := []Meta{{"type": "text", "text": m.Text()}}
		return []any{Meta{"type": "user_input", "content": content}}
	}
	steps := c.turn(m)
	for _, i := range m.Invocations() {
		steps = append(steps, Meta{
			"type":     "function_result",
			"call_id":  i.ID(),
			"name":     i.Name(),
			"result":   string(i.Output()),
			"is_error": i.Failed(),
		})
	}
	return steps
}

// turn returns what the model did, as the vendor sent it when that is known.
func (c completer) turn(m Message) []any {
	var steps []any
	for step := range m.Native().Each() {
		steps = append(steps, step)
	}
	if len(steps) > 0 {
		return steps
	}
	if m.Text() != "" {
		content := []Meta{{"type": "text", "text": m.Text()}}
		steps = append(steps, Meta{"type": "model_output", "content": content})
	}
	for _, i := range m.Invocations() {
		steps = append(steps, Meta{
			"type":      "function_call",
			"id":        i.ID(),
			"name":      i.Name(),
			"arguments": i.Input(),
		})
	}
	return steps
}

// reply turns an interaction into an assistant turn.
func (c completer) reply(res JSON) (Message, error) {
	switch status := res.Text("status"); status {
	case "completed", "requires_action":
	case "incomplete", "budget_exceeded":
		return Message{}, ErrTruncated.New("%s", status)
	default:
		return Message{}, ErrLLM.New("interaction %q", status)
	}
	var text strings.Builder
	var calls []Invocation
	for step := range res.Each("steps") {
		switch step.Text("type") {
		case "model_output":
			for part := range step.Each("content") {
				text.WriteString(part.Text("text"))
			}
		case "function_call":
			id, name := step.Text("id"), step.Text("name")
			call, err := NewInvocation(id, name, step.Select("arguments"))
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
	input := res.Int("usage.total_input_tokens")
	cached := res.Int("usage.total_cached_tokens")
	output := res.Int("usage.total_output_tokens") + res.Int("usage.total_thought_tokens")
	m.SetUsage(input, cached, output)
	m.SetNative(res.Select("steps"))
	return m, nil
}
