// Package form renders Form: a form element that stacks its fields and
// sets where and how they are sent.
//
//	Form(
//		Field(FieldLabel(Text("Email")), Input().TypeEmail().Name("email")),
//		Button(Text("Subscribe")).TypeSubmit(),
//	).Action("/subscribe").MethodPost()
package form

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
