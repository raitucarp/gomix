package field

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/validation"
)

// ValidationErrors marks the field invalid when failures hold one for its
// control's name, as gomix.BindForm or validation.Check gave them, and
// shows the failure's message, in the page's language, in the field's
// first ErrorText when that is empty, or in one it adds. A field whose
// control has no name, or whose name did not fail, is left as it is.
//
//	form, failures := BindForm[SignUp](page)
//	Field(
//		FieldLabel(Text("Email")),
//		Input().TypeEmail().Name("email").Value(form.Email),
//	).ValidationErrors(failures)
func (field *RootComponent) ValidationErrors(failures validation.Errors) *RootComponent {
	if field.control == nil {
		return field
	}
	failure, failed := failures.For(attribute(field.control.node, "name"))
	if !failed {
		return field
	}
	message := element.Translation(failure.Message)
	if len(field.errors) == 0 {
		errorText := ErrorText(message)
		field.errors = append(field.errors, errorText)
		field.element.Children(errorText.element)
	} else if first := field.errors[0].element; first.GetNode().FirstChild == nil {
		first.Children(message)
	}
	field.state.invalid = true
	field.wire()
	return field
}
