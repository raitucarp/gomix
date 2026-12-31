package hyperscript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// Json is a Go value written as a hyperscript literal: structs and maps
// as objects, slices as arrays, and strings, numbers, booleans and nil as
// themselves. It is written as encoding/json would encode it, so struct
// tags apply.
func Json(goValue any) Value {
	encoded, err := json.Marshal(goValue)
	if err != nil {
		panic(fmt.Sprintf("gomix: %v cannot be written for hyperscript: %v", goValue, err))
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		panic(fmt.Sprintf("gomix: %v cannot be read back for hyperscript: %v", goValue, err))
	}
	return literalOf(decoded)
}

// literalOf writes a decoded JSON value as a hyperscript literal.
func literalOf(decoded any) Value {
	switch typed := decoded.(type) {
	case nil:
		return Null()
	case bool:
		return Boolean(typed)
	case json.Number:
		return plain(typed.String())
	case string:
		return Words(typed)
	case []any:
		items := make([]Expression, len(typed))
		for index, item := range typed {
			items[index] = literalOf(item)
		}
		return Array(items...)
	case map[string]any:
		names := make([]string, 0, len(typed))
		for name := range typed {
			names = append(names, name)
		}
		sort.Strings(names)
		fields := make([]Field, len(names))
		for index, name := range names {
			fields[index] = Named(PropertyName(name), literalOf(typed[name]))
		}
		return Object(fields...)
	}
	panic(fmt.Sprintf("gomix: %T cannot be written for hyperscript", decoded))
}

// JsonNamespace is JavaScript's JSON object, for its methods.
func JsonNamespace() Value { return plain("JSON") }

// Methods of JSON.
const (
	MethodStringify MethodName = "stringify"
	MethodParse     MethodName = "parse"
)

// FieldName is the name Json writes a field of Record under: its JSON
// tag's name, or the field's own name. field returns a pointer to the
// field, so the compiler checks it:
//
//	stallName := FieldName(func(stall *marketStall) any { return &stall.Name })
func FieldName[Record any](field func(record *Record) any) PropertyName {
	var record Record
	pointer := reflect.ValueOf(field(&record))
	recordType := reflect.TypeOf(record)
	if pointer.Kind() != reflect.Pointer || recordType.Kind() != reflect.Struct {
		panic("gomix: FieldName needs a struct and a pointer to one of its fields")
	}
	offset := pointer.Pointer() - reflect.ValueOf(&record).Pointer()
	for index := range recordType.NumField() {
		candidate := recordType.Field(index)
		if candidate.Offset != offset || candidate.Type != pointer.Type().Elem() {
			continue
		}
		name, _, _ := strings.Cut(candidate.Tag.Get("json"), ",")
		if name == "-" {
			panic(fmt.Sprintf("gomix: field %s is left out of JSON", candidate.Name))
		}
		if name == "" {
			name = candidate.Name
		}
		return PropertyName(name)
	}
	panic(fmt.Sprintf("gomix: the pointer FieldName was given is not to a field of %s", recordType))
}
