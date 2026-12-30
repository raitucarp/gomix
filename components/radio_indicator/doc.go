// Package radio_indicator draws the circle and dot of a radio button: the
// visual indicator that radio-like components share.
//
// A radio indicator is decorative and hidden from assistive technology; the
// control it decorates carries the state. It is checked by its own
// option, or by the native radio button right before it, so a label
// holding a visually hidden radio button and a radio indicator works without
// any script.
//
//	Label(
//		VisuallyHiddenOf(Input().Type("radio").Name("plan")),
//		RadioIndicator().PaletteBlue(),
//		Text("Monthly"),
//	)
package radio_indicator

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
