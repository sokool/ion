// Package opencode connects llm to the models of the OpenCode gateway, using the
// native API of each family: Messages for Claude, Interactions for Gemini and
// Responses for the rest.
//
// Importing it registers the vendor "opencode" when OPENCODE_URL is set, for
// example https://bearer:KEY@opencode.ai/inference.
package opencode

import (
	"os"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

var (
	name = "opencode"
	log  = NewLogger(name)
	api  *API
)

func init() {
	const env = "OPENCODE_URL"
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

// NewCompleter returns a Completer reaching every model of the gateway at a.
func NewCompleter(a *API) Completer {
	return completer{a}
}
