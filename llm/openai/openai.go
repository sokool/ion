// Package openai connects llm to OpenAI through its Responses API.
//
// Importing it registers the vendor "openai" when OPENAI_URL is set, for example
// https://bearer:KEY@api.openai.com.
package openai

import (
	"os"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

var (
	name = "openai"
	log  = NewLogger(name)
	api  *API
)

func init() {
	const env = "OPENAI_URL"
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

// NewCompleter returns a Completer speaking the Responses API at a. A path in
// the URL of a is kept in front of the API path.
func NewCompleter(a *API) Completer {
	return completer{a}
}
