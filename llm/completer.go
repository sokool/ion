package llm

import "github.com/sokool/ion"

// Completer produces the next assistant turn of a conversation. Vendor adapters
// implement it.
type Completer interface {
	Complete(ion.Context, Prompt) (Message, error)
}
