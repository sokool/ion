package llm

import "github.com/sokool/ion"

// Tool describes a function a model may ask to run.
type Tool struct {
	Name        string
	Description string
	Input       ion.JSON // JSON Schema of the arguments
}
