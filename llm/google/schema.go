package google

import (
	"slices"
	"strings"

	. "github.com/sokool/ion"
	"github.com/tidwall/sjson"
)

// schema adapts a JSON Schema to function parameters of Gemini, which accept a
// subset of OpenAPI.
type schema struct{ JSON }

// open returns the schema without additionalProperties.
func (s schema) open() JSON {
	out, err := sjson.DeleteBytes(slices.Clone(s.JSON), "additionalProperties")
	if err != nil {
		return s.JSON
	}
	res := JSON(out)
	escape := strings.NewReplacer(`\`, `\\`, ".", `\.`, "*", `\*`, "?", `\?`)
	for property, name := range s.Each("properties") {
		if res.Set("properties."+escape.Replace(name), schema{property}.open()) != nil {
			return s.JSON
		}
	}
	if items := s.Select("items"); !items.IsEmpty() {
		if res.Set("items", schema{items}.open()) != nil {
			return s.JSON
		}
	}
	return res
}
