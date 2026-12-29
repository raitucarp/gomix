// Package textarea renders a multi-line text field: Chakra UI's Textarea
// and the multi-line variant of Open UI's text input.
//
// It is a native textarea, submitted with its form. Autoresize grows it
// with its content through CSS field-sizing; where the browser lacks
// field-sizing, a small script does the same.
//
//	Textarea().Name("message").Placeholder("Tell us more").Autoresize()
package textarea

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
