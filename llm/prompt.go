package llm

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"

	"github.com/sokool/ion"
)

// Prompt is everything a Completer needs to produce the next turn.
type Prompt struct {
	Model       string    // without the vendor prefix when it reaches an adapter
	Instruction string    // who the model is and how it should behave
	Session     string    // identifies the conversation for routing and caching
	History     []Message // the conversation so far, oldest first
	Tools       []Tool    // tools the model may ask to run
	Schema      ion.JSON  // JSON Schema of the answer, empty for plain text
	Options     ion.Meta  // vendor specific request fields
}

// Extend adds Options to the request body of a vendor and returns it. An option
// replaces a field of the same name, except that objects are merged one level
// deep.
func (p Prompt) Extend(body ion.Meta) ion.Meta {
	for name, value := range p.Options {
		have, object := body[name].(ion.Meta)
		if !object {
			body[name] = value
			continue
		}
		switch v := value.(type) {
		case ion.Meta:
			maps.Copy(have, v)
		case map[string]any:
			maps.Copy(have, v)
		default:
			body[name] = value
		}
	}
	return body
}

// digest identifies what p asks, ignoring who asks it and when.
func (p Prompt) digest() (string, error) {
	p.Session = ""
	p.History = slices.Clone(p.History)
	for i := range p.History {
		p.History[i].id = ""
		p.History[i].SetUsage(0, 0, 0)
	}
	b, err := json.Marshal(p)
	if err != nil {
		return "", ErrLLM.New("prompt digest %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
