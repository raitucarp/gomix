// Package input renders a single-line text field: Chakra UI's Input and
// InputGroup, and Open UI's text input.
//
// The input is a native input element, so it submits with its form and
// keeps every browser feature: autofill, validation, the right keyboard on
// phones. A group attaches addons (boxes of text beside the field) and
// elements (icons or buttons drawn inside it) without script.
//
//	InputGroup(
//		InputAddon(Text("https://")),
//		Input().Name("website").Placeholder("example.com"),
//		InputEndElement(GlyphRender(GlyphSearch)),
//	)
//
// Inside a Field, the field labels the input and passes on its state.
package input

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
