package schema

import "encoding/json"

// context is the vocabulary every document is written in.
const context = "https://schema.org"

// Thing is a schema.org type: SchemaType names it.
type Thing interface {
	SchemaType() string
}

// Document writes things as one JSON-LD document: a single thing on its
// own, several as a graph.
func Document(things ...Thing) ([]byte, error) {
	if len(things) == 1 {
		return withFields(things[0], map[string]any{"@context": context})
	}
	return json.Marshal(struct {
		Context string  `json:"@context"`
		Graph   []Thing `json:"@graph"`
	}{context, things})
}

// typed writes a thing with its type named: value is the thing as a type
// with no methods, so writing it does not come back here.
func typed(thing Thing, value any) ([]byte, error) {
	return withFields(value, map[string]any{"@type": thing.SchemaType()})
}

// withFields writes value with more fields added to its own.
func withFields(value any, fields map[string]any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	object := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, err
	}
	for name, field := range fields {
		encoded, err := json.Marshal(field)
		if err != nil {
			return nil, err
		}
		object[name] = encoded
	}
	return json.Marshal(object)
}
