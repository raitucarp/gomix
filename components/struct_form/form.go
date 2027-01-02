package struct_form

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/form"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// Form is a form built from a struct of type Value, showing and filling
// the struct it was given.
type Form[Value any] struct {
	value       *Value
	fields      []Field
	name        string
	action      string
	method      form.Method
	submit      components.IsComponent
	labels      map[string]i18n.Phrase
	hints       map[string]i18n.Phrase
	choices     map[string][]Choice
	errors      FieldErrors
	noValidate  bool
	hiddenNames []string
	shownNames  []string
}

// For builds the form of a struct, showing the values it holds. The form
// is named after the struct's type, such as "signup" for Signup.
func For[Value any](value *Value) *Form[Value] {
	structType := reflect.TypeFor[Value]()
	if structType.Kind() != reflect.Struct {
		panic(fmt.Sprintf("struct_form: For needs a pointer to a struct, not to %s", structType))
	}
	return &Form[Value]{
		value:   value,
		fields:  describe(structType, nil),
		name:    strings.ToLower(strings.ReplaceAll(words(structType.Name()), " ", "-")),
		method:  form.Post,
		labels:  map[string]i18n.Phrase{},
		hints:   map[string]i18n.Phrase{},
		choices: map[string][]Choice{},
	}
}

// Name names the form. The fields' ids start with it, so two forms of
// one struct on a page need different names.
func (structForm *Form[Value]) Name(name string) *Form[Value] {
	structForm.name = name
	return structForm
}

// Action sets the address the form is sent to.
func (structForm *Form[Value]) Action(address string) *Form[Value] {
	structForm.action = address
	return structForm
}

// Method sets how the form is sent; it is post unless set.
func (structForm *Form[Value]) Method(method form.Method) *Form[Value] {
	structForm.method = method
	return structForm
}

// NoValidate sends the form without the browser's checks, for a server
// that shows its own errors.
func (structForm *Form[Value]) NoValidate() *Form[Value] {
	structForm.noValidate = true
	return structForm
}

// SubmitText labels the submit button; it says "Submit" unless set.
func (structForm *Form[Value]) SubmitText(text string) *Form[Value] {
	structForm.submit = element.Text(text)
	return structForm
}

// SubmitTranslation labels the submit button with a phrase said in the
// page's language.
func (structForm *Form[Value]) SubmitTranslation(phrase i18n.Phrase) *Form[Value] {
	structForm.submit = element.Translation(phrase)
	return structForm
}

// Label labels a field with a phrase said in the page's language, in place
// of its label tag. field points at a field of the struct given to For.
func (structForm *Form[Value]) Label(field any, phrase i18n.Phrase) *Form[Value] {
	structForm.labels[structForm.nameOf(field, "Label")] = phrase
	return structForm
}

// Hint gives a field a hint said in the page's language, in place of its
// hint tag. field points at a field of the struct given to For.
func (structForm *Form[Value]) Hint(field any, phrase i18n.Phrase) *Form[Value] {
	structForm.hints[structForm.nameOf(field, "Hint")] = phrase
	return structForm
}

// Choices makes a field a select offering choices, in place of its
// options tag. field points at a field of the struct given to For.
func (structForm *Form[Value]) Choices(field any, choices ...Choice) *Form[Value] {
	name := structForm.nameOf(field, "Choices")
	structForm.choices[name] = choices
	for position := range structForm.fields {
		if structForm.fields[position].Name == name {
			structForm.fields[position].Control = ControlSelect
			structForm.fields[position].Options = structForm.fields[position].Options[:0]
			for _, choice := range choices {
				structForm.fields[position].Options = append(structForm.fields[position].Options, choice.value)
			}
		}
	}
	return structForm
}

// Hidden sends fields as hidden inputs instead of showing them, such as
// the answers of earlier steps. Each points at a field of the struct
// given to For.
func (structForm *Form[Value]) Hidden(fields ...any) *Form[Value] {
	for _, field := range fields {
		structForm.hiddenNames = append(structForm.hiddenNames, structForm.nameOf(field, "Hidden"))
	}
	return structForm
}

// Show shows only some fields and sends the others as hidden inputs, so
// a form split into steps keeps the answers of the other steps. Each
// points at a field of the struct given to For; calling Show again
// replaces the fields it shows, and calling it with none shows them all.
func (structForm *Form[Value]) Show(fields ...any) *Form[Value] {
	structForm.shownNames = nil
	for _, field := range fields {
		structForm.shownNames = append(structForm.shownNames, structForm.nameOf(field, "Show"))
	}
	return structForm
}

// Errors shows errors beside their fields and marks the fields invalid.
// Check makes them, and so can any validator that keys them by the
// submitted field names.
func (structForm *Form[Value]) Errors(errors FieldErrors) *Form[Value] {
	if structForm.errors == nil {
		structForm.errors = FieldErrors{}
	}
	for name, phrase := range errors {
		structForm.errors[name] = phrase
	}
	return structForm
}

// Error shows an error beside one field. field points at a field of the
// struct given to For.
func (structForm *Form[Value]) Error(field any, phrase i18n.Phrase) *Form[Value] {
	return structForm.Errors(FieldErrors{structForm.nameOf(field, "Error"): phrase})
}

// Describe lists the form's fields with their controls and checks, in the
// order they are shown.
func (structForm *Form[Value]) Describe() []Field {
	return append([]Field(nil), structForm.fields...)
}

// NameOf returns the name a field is submitted under, the key of its
// FieldErrors. field points at a field of the struct given to For.
func (structForm *Form[Value]) NameOf(field any) string {
	return structForm.nameOf(field, "NameOf")
}

// Value returns the struct the form shows and fills.
func (structForm *Form[Value]) Value() *Value { return structForm.value }

// nameOf finds the field pointer points at and returns its submitted
// name. A pointer to anything else is a mistake in the program, so it
// panics, naming the method it was given to.
func (structForm *Form[Value]) nameOf(pointer any, method string) string {
	target := reflect.ValueOf(pointer)
	if target.Kind() == reflect.Pointer && !target.IsNil() {
		root := reflect.ValueOf(structForm.value).Elem()
		for _, field := range structForm.fields {
			candidate := root.FieldByIndex(field.index)
			if candidate.Addr().Pointer() == target.Pointer() && candidate.Type() == target.Elem().Type() {
				return field.Name
			}
		}
	}
	panic(fmt.Sprintf("struct_form: %s needs a pointer to a shown field of the struct given to For", method))
}
