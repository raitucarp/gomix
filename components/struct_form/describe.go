package struct_form

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// timeType is time.Time, entered with a date control.
var timeType = reflect.TypeFor[time.Time]()

// describe lists the fields of a struct type that the form can show, in
// the order they are declared; embedded structs give their own fields.
func describe(structType reflect.Type, prefix []int) []Field {
	var fields []Field
	for position := range structType.NumField() {
		structField := structType.Field(position)
		index := append(slices.Clone(prefix), position)
		if structField.Anonymous && structField.Type.Kind() == reflect.Struct && structField.Type != timeType {
			fields = append(fields, describe(structField.Type, index)...)
			continue
		}
		if !structField.IsExported() || structField.Tag.Get(tagName) == skipped {
			continue
		}
		if field, supported := describeField(structField, index); supported {
			fields = append(fields, field)
		}
	}
	return fields
}

// describeField reads one struct field's type and tags, and reports
// whether the form can show it.
func describeField(structField reflect.StructField, index []int) (Field, bool) {
	tag := structField.Tag
	field := Field{
		Name:          structField.Name,
		index:         index,
		kind:          structField.Type.Kind(),
		isTime:        structField.Type == timeType,
		label:         tag.Get(tagLabel),
		hint:          tag.Get(tagHint),
		placeholder:   tag.Get(tagPlaceholder),
		Required:      tag.Get(tagRequired) == "true",
		MinimumLength: whole(tag.Get(tagMinLength)),
		MaximumLength: whole(tag.Get(tagMaxLength)),
		Minimum:       tag.Get(tagMinimum),
		Maximum:       tag.Get(tagMaximum),
		Pattern:       tag.Get(tagPattern),
	}
	if name := tag.Get(tagName); name != "" {
		field.Name = name
	}
	if field.label == "" {
		field.label = words(structField.Name)
	}
	if options := tag.Get(tagOptions); options != "" {
		for option := range strings.SplitSeq(options, optionSeparator) {
			field.Options = append(field.Options, strings.TrimSpace(option))
		}
	}
	control, supported := defaultControl(field)
	if !supported {
		return Field{}, false
	}
	field.Control = control
	if named := Control(tag.Get(tagInput)); slices.Contains(controls, named) {
		field.Control = named
	}
	return field, true
}

// defaultControl is the control a field's Go type asks for, and whether
// the form can show the type at all.
func defaultControl(field Field) (Control, bool) {
	switch {
	case field.isTime:
		return ControlDate, true
	case len(field.Options) > 0 && field.kind == reflect.String:
		return ControlSelect, true
	}
	switch field.kind {
	case reflect.String:
		return ControlText, true
	case reflect.Bool:
		return ControlCheckbox, true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return ControlNumber, true
	}
	return "", false
}

// whole reads a tag's whole number, or zero.
func whole(text string) int {
	number, _ := strconv.Atoi(text)
	return number
}
