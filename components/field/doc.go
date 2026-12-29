// Package field labels one form control and describes it: Chakra UI's
// Field and the label, hint and error parts of Open UI's text input.
//
// The field finds the control among its children, whatever component drew
// it: a native input, select or textarea, or any element with a widget
// role such as slider or radiogroup. It gives the control an id, points
// the label at it, links the helper and error texts with
// aria-describedby, and passes the field's state on: invalid sets
// aria-invalid, required, disabled and read-only set the native attributes
// or their ARIA equivalents. The error text only shows while the field is
// invalid. Everything is rendered on the server.
//
//	Field(
//		FieldLabel(Text("Email")),
//		Input().TypeEmail().Name("email"),
//		FieldHelperText(Text("We never share your email.")),
//		FieldErrorText(Text("Enter a valid email address.")),
//	).Required().Invalid()
package field

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
