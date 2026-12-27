package opencode

import (
	"maps"
	"strings"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
	"github.com/sokool/ion/llm/anthropic"
	"github.com/sokool/ion/llm/google"
	"github.com/sokool/ion/llm/openai"
)

// completer routes each model to the API family it speaks.
type completer struct{ api *API }

func (c completer) Complete(ctx Context, p Prompt) (Message, error) {
	family, format := "openai", openai.NewCompleter
	switch {
	case strings.HasPrefix(p.Model, "claude"):
		family, format = "anthropic", anthropic.NewCompleter
	case strings.HasPrefix(p.Model, "gemini"):
		family, format = "google", google.NewCompleter
	}
	a, err := c.gateway(family, p.Session)
	if err != nil {
		return Message{}, err
	}
	return format(a).Complete(ctx, p)
}

// gateway returns the API of one family for one conversation. The session header
// keeps the routing and the prompt cache of a conversation together.
func (c completer) gateway(family, session string) (*API, error) {
	a, err := APIFromURL(c.api.URL.JoinPath(family).String())
	if err != nil {
		return nil, err
	}
	maps.Copy(a.Headers, c.api.Headers)
	a.Proxy, a.Errors = c.api.Proxy, c.api.Errors
	a.Header("User-Agent", "ion-llm")
	a.Header("x-opencode-session", "%s", session)
	return a, nil
}
