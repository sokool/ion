package llm

import (
	"encoding/json"
	"reflect"

	"github.com/alecthomas/jsonschema"
	"github.com/sokool/ion"
)

// schema derives the JSON Schema of a Go struct. Recursive types are not
// supported.
type schema struct{ reflect.Type }

// JSON returns the schema with nested types written in place.
func (s schema) JSON() (ion.JSON, error) {
	if s.Kind() != reflect.Struct {
		return nil, ErrLLM.New("%s must be a struct", s.Type)
	}
	r := jsonschema.Reflector{ExpandedStruct: true, DoNotReference: true}
	doc := r.ReflectFromType(s.Type).Type
	doc.Version = ""
	return json.Marshal(doc)
}
