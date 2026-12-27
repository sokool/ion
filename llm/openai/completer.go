package openai

import (
	"path"
	"strings"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

// completer translates between llm and the Responses API.
type completer struct{ api *API }

func (c completer) Complete(ctx Context, p Prompt) (Message, error) {
	endpoint := path.Join("/", c.api.URL.Path, "v1/responses")
	res, err := c.api.Endpoint(endpoint).Context(ctx).Post(c.request(p))
	if err != nil {
		return Message{}, err
	}
	return c.reply(res)
}

// request builds the body. Nothing is stored by the vendor, so the whole history
// is sent each time, with reasoning kept in encrypted form.
func (c completer) request(p Prompt) Meta {
	var input []any
	for _, m := range p.History {
		input = append(input, c.items(m)...)
	}
	body := Meta{
		"model":   p.Model,
		"input":   input,
		"store":   false,
		"include": []string{"reasoning.encrypted_content"},
	}
	if p.Instruction != "" {
		body["instructions"] = p.Instruction
	}
	if len(p.Tools) > 0 {
		body["tools"] = c.tools(p.Tools)
	}
	if len(p.Schema) > 0 {
		answer, strict := schema{p.Schema}.strict()
		format := Meta{"type": "json_schema", "name": "answer", "schema": answer}
		format["strict"] = strict
		body["text"] = Meta{"format": format}
	}
	return p.Extend(body)
}

func (c completer) tools(tools []Tool) []Meta {
	var out []Meta
	for _, t := range tools {
		parameters, strict := schema{t.Input}.strict()
		out = append(out, Meta{
			"type":        "function",
			"name":        t.Name,
			"description": t.Description,
			"parameters":  parameters,
			"strict":      strict,
		})
	}
	return out
}

// items translates one turn into input items, followed by the results of the
// tools it asked for.
func (c completer) items(m Message) []any {
	if m.Role() == RoleUser {
		return []any{Meta{"role": "user", "content": m.Text()}}
	}
	items := c.turn(m)
	for _, i := range m.Invocations() {
		items = append(items, Meta{
			"type":    "function_call_output",
			"call_id": i.ID(),
			"output":  string(i.Output()),
		})
	}
	return items
}

// turn returns what the model said, as the vendor sent it when that is known.
func (c completer) turn(m Message) []any {
	var items []any
	for item := range m.Native().Each() {
		items = append(items, item)
	}
	if len(items) > 0 {
		return items
	}
	if m.Text() != "" {
		items = append(items, Meta{"role": "assistant", "content": m.Text()})
	}
	for _, i := range m.Invocations() {
		items = append(items, Meta{
			"type":      "function_call",
			"call_id":   i.ID(),
			"name":      i.Name(),
			"arguments": string(i.Input()),
		})
	}
	return items
}

// reply turns a response into an assistant turn.
func (c completer) reply(res JSON) (Message, error) {
	switch status := res.Text("status"); status {
	case "completed":
	case "incomplete":
		reason := res.Text("incomplete_details.reason")
		if reason == "content_filter" {
			return Message{}, ErrRefused.New("%s", reason)
		}
		return Message{}, ErrTruncated.New("%s", reason)
	default:
		return Message{}, ErrLLM.New("response %q %s", status, res.Text("error.message"))
	}
	var text strings.Builder
	var calls []Invocation
	for item := range res.Each("output") {
		switch item.Text("type") {
		case "message":
			for part := range item.Each("content") {
				if part.Text("type") == "refusal" {
					return Message{}, ErrRefused.New("%s", part.Text("refusal"))
				}
				text.WriteString(part.Text("text"))
			}
		case "function_call":
			arguments := JSON(item.Text("arguments"))
			call, err := NewInvocation(item.Text("call_id"), item.Text("name"), arguments)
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
	input := res.Int("usage.input_tokens")
	cached := res.Int("usage.input_tokens_details.cached_tokens")
	m.SetUsage(input, cached, res.Int("usage.output_tokens"))
	m.SetNative(res.Select("output"))
	return m, nil
}
