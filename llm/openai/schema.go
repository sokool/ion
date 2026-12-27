package openai

import (
	"slices"
	"strings"

	. "github.com/sokool/ion"
)

// schema adapts a JSON Schema to the strict mode of the Responses API.
type schema struct{ JSON }

// strict returns the schema with every property required and the optional ones
// nullable, as strict mode demands. It reports false and returns the schema as
// it was when strict mode cannot express it, such as for maps.
func (s schema) strict() (JSON, bool) {
	out := slices.Clone(s.JSON)
	switch out.Text("type") {
	case "object":
		if !out.Select("properties").IsObject() && out.Text("properties") != "{}" {
			return s.JSON, false
		}
		if out.Text("additionalProperties") != "false" {
			return s.JSON, false
		}
		var required []string
		var listed []string
		if err := out.Select("required").To(&listed); err != nil {
			return s.JSON, false
		}
		for property, name := range s.Each("properties") {
			child, ok := schema{property}.strict()
			if !ok {
				return s.JSON, false
			}
			if !slices.Contains(listed, name) {
				child = schema{child}.nullable()
			}
			if err := out.Set("properties."+s.escape(name), child); err != nil {
				return s.JSON, false
			}
			required = append(required, name)
		}
		if required == nil {
			required = []string{}
		}
		if err := out.Set("required", required); err != nil {
			return s.JSON, false
		}
	case "array":
		items, ok := schema{s.Select("items")}.strict()
		if !ok || out.Set("items", items) != nil {
			return s.JSON, false
		}
	case "string":
		if !s.formatted() {
			return s.JSON, false
		}
	case "integer", "number", "boolean":
	default:
		return s.JSON, false
	}
	return out, true
}

// formatted reports whether strict mode knows the format of a string.
func (s schema) formatted() bool {
	switch s.Text("format") {
	case "", "date-time", "time", "date", "duration", "email", "hostname", "ipv4", "ipv6", "uuid":
		return s.Select("media").IsEmpty()
	}
	return false
}

// nullable lets the value also be null.
func (s schema) nullable() JSON {
	out := slices.Clone(s.JSON)
	if err := out.Set("type", []string{out.Text("type"), "null"}); err != nil {
		return s.JSON
	}
	if out.Select("enum").IsEmpty() {
		return out
	}
	if err := out.Set("enum.-1", nil); err != nil {
		return s.JSON
	}
	return out
}

// escape makes a property name usable as a segment of a JSON path.
func (s schema) escape(name string) string {
	return strings.NewReplacer(`\`, `\\`, ".", `\.`, "*", `\*`, "?", `\?`).Replace(name)
}
