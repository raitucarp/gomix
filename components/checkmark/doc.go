// Package checkmark draws the box and tick of a checkbox: Chakra UI's
// Checkmark, the visual indicator that checkbox-like components share.
//
// A checkmark is decorative and hidden from assistive technology; the
// control it decorates carries the state. It is checked, indeterminate
// or unchecked by its own options, or by the native checkbox right before
// it, so a label holding a visually hidden checkbox and a checkmark works
// without any script.
//
//	Label(
//		VisuallyHiddenOf(Input().Type("checkbox")),
//		Checkmark().PaletteBlue(),
//		Text("Email me updates"),
//	)
package checkmark

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
