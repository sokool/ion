// Package llm talks to large language models of many vendors through one API.
//
// An Agent addresses a model as "vendor/model". The vendor is selected by
// importing its adapter, which registers itself when its URL variable is set:
//
//	import _ "github.com/sokool/ion/llm/openai"
package llm

import "github.com/sokool/ion"

var (
	// ErrLLM classifies errors of this package and its adapters.
	ErrLLM = ion.Errorf("llm")
	// ErrTruncated reports an answer cut off by a token limit.
	ErrTruncated = ErrLLM.New("truncated")
	// ErrRefused reports a model that declined to answer.
	ErrRefused = ErrLLM.New("refused")
	// ErrSteps reports an Agent that ran out of rounds before a final answer.
	ErrSteps = ErrLLM.New("step limit reached")
)
