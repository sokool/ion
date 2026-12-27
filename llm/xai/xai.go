// Package xai connects llm to Grok models of xAI, which speak the Responses API
// of package openai.
//
// Importing it registers the vendor "xai" when XAI_URL is set, for example
// https://bearer:KEY@api.x.ai.
package xai

import (
	"os"

	. "github.com/sokool/ion"
	. "github.com/sokool/ion/llm"
	"github.com/sokool/ion/llm/openai"
)

var (
	name = "xai"
	log  = NewLogger(name)
	api  *API
)

func init() {
	const env = "XAI_URL"
	if os.Getenv(env) == "" {
		return
	}
	var err error
	if api, err = NewAPI(env); err != nil {
		log.Fatalf("%s", err)
	}
	Vendors.Use(name, openai.NewCompleter(api))
	log.Infof("registered %s", api.URL.Host)
}
