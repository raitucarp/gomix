// Package checkbox_indicator draws the box and tick of a checkbox: the visual
// indicator that checkbox-like components share.
//
// A checkbox indicator is decorative and hidden from assistive technology; the
// control it decorates carries the state. It is checked, indeterminate or
// unchecked by its own options, or by the native checkbox right before it, so
// a label holding a visually hidden checkbox and a checkbox indicator works
// without any script.
//
//	Label(
//		VisuallyHiddenOf(Input().Type("checkbox")),
//		CheckboxIndicator().PaletteBlue(),
//		Text("Email me updates"),
//	)
package checkbox_indicator

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
