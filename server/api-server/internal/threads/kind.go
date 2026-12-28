package threads

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Kind is one sort of activity and what it needs to start.
type Kind struct {
	Name string
	// Inputs is a struct type; its Huma tags are the JSON schema a thread's inputs must match.
	Inputs reflect.Type
	// Title names a thread from its (valid) inputs.
	Title func(inputs json.RawMessage) string
}

var registry = huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)

// schemaOf is t's JSON schema, written out in full rather than as a reference.
func schemaOf(t reflect.Type) *huma.Schema {
	return huma.SchemaFromType(registry, t)
}

// validate checks raw against t's schema. The error lists every problem.
func validate(t reflect.Type, raw []byte) error {
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&v); err != nil {
		return errors.New("not valid JSON")
	}
	var res huma.ValidateResult
	huma.Validate(registry, schemaOf(t), huma.NewPathBuffer(nil, 0), huma.ModeWriteToServer, v, &res)
	return errors.Join(res.Errors...)
}
