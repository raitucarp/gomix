package openapi

import (
	"encoding/json"
	"strings"
)

// SchemaType is a JSON type a schema allows.
type SchemaType string

// The JSON types.
const (
	TypeObject  SchemaType = "object"
	TypeArray   SchemaType = "array"
	TypeString  SchemaType = "string"
	TypeInteger SchemaType = "integer"
	TypeNumber  SchemaType = "number"
	TypeBoolean SchemaType = "boolean"
	TypeNull    SchemaType = "null"
)

// Schema describes a value, as JSON Schema 2020-12 does. A schema with a
// Reference stands for the named schema it points at.
type Schema struct {
	Reference            string             `json:"$ref,omitempty"`
	Types                []SchemaType       `json:"-"`
	Format               string             `json:"format,omitempty"`
	ContentEncoding      string             `json:"contentEncoding,omitempty"`
	Description          string             `json:"description,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	PropertyOrder        []string           `json:"-"`
	Required             []string           `json:"required,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty"`
}

// referencePrefix starts the reference to a schema of the components.
const referencePrefix = "#/components/schemas/"

// ReferenceTo is a schema that points at the components' schema called
// name.
func ReferenceTo(name string) *Schema {
	return &Schema{Reference: referencePrefix + name}
}

// ReferenceName is the name of the schema a reference points at, or ""
// for a schema that is no reference.
func (schema *Schema) ReferenceName() string {
	name, _ := strings.CutPrefix(schema.Reference, referencePrefix)
	return name
}

// MarshalJSON writes the schema, with type as one name or as a list when it
// allows more than one.
func (schema *Schema) MarshalJSON() ([]byte, error) {
	type plain Schema
	written := struct {
		Type any `json:"type,omitempty"`
		*plain
	}{plain: (*plain)(schema)}
	switch len(schema.Types) {
	case 0:
	case 1:
		written.Type = schema.Types[0]
	default:
		written.Type = schema.Types
	}
	return json.Marshal(written)
}

// UnmarshalJSON reads a schema whose type is one name or a list.
func (schema *Schema) UnmarshalJSON(data []byte) error {
	type plain Schema
	read := struct {
		Type json.RawMessage `json:"type"`
		*plain
	}{plain: (*plain)(schema)}
	if err := json.Unmarshal(data, &read); err != nil {
		return err
	}
	if len(read.Type) == 0 {
		return nil
	}
	var one SchemaType
	if err := json.Unmarshal(read.Type, &one); err == nil {
		schema.Types = []SchemaType{one}
		return nil
	}
	return json.Unmarshal(read.Type, &schema.Types)
}
