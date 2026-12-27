// Package google connects llm to Gemini models through the Interactions API.
//
// Importing it registers the vendor "google" when GEMINI_URL is set, for example
// https://x-goog-api-key:KEY@generativelanguage.googleapis.com.
package google

import (
	"os"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
)

var (
	name = "google"
	log  = NewLogger(name)
	api  *API
)

func init() {
	const env = "GEMINI_URL"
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

// NewCompleter returns a Completer speaking the Interactions API at a. A path in
// the URL of a is kept in front of the API path.
func NewCompleter(a *API) Completer {
	return completer{a}
}
