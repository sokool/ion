// Package anthropic connects llm to Claude models through the Messages API.
//
// Importing it registers the vendor "anthropic" when ANTHROPIC_URL is set, for
// example https://x-api-key:KEY@api.anthropic.com. Claude requires a limit of
// the answer length; it is 16000 tokens unless Options set "max_tokens".
package anthropic

import (
	"os"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

var (
	name = "anthropic"
	log  = NewLogger(name)
	api  *API
)

func init() {
	const env = "ANTHROPIC_URL"
	if os.Getenv(env) == "" {
		return
	}
	var err error
	if api, err = NewAPI(env); err != nil {
		log.Fatalf("%s", err)
	}
	Vendors.Use(name, NewCompleter(api))
	log.Infof("registered %s", api.URL.Host)
}

// NewCompleter returns a Completer speaking the Messages API at a. A path in
// the URL of a is kept in front of the API path.
func NewCompleter(a *API) Completer {
	return completer{a}
}
