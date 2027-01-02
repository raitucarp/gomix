package struct_form

import "reflect"

// Field describes one field of the form: its name, its control and the
// checks its tags ask for. Describe lists them, so a validator can check
// the same rules the browser does.
type Field struct {
	// Name is the name the field is submitted under.
	Name string
	// Control is how the field is entered.
	Control Control
	// Required asks for a value: text that is not empty, a ticked
	// checkbox or a date that is set.
	Required bool
	// MinimumLength and MaximumLength bound a text's length in
	// characters; zero means no bound.
	MinimumLength int
	MaximumLength int
	// Minimum and Maximum bound a number or a date, written as the
	// control writes its value; empty means no bound.
	Minimum string
	Maximum string
	// Pattern is a regular expression the whole text must match.
	Pattern string
	// Options are the values a select offers.
	Options []string

	// label, hint and placeholder are the tags' texts.
	label       string
	hint        string
	placeholder string
	// index finds the field in the struct.
	index []int
	// kind is the field's Go kind, and isTime marks a time.Time.
	kind   reflect.Kind
	isTime bool
}
