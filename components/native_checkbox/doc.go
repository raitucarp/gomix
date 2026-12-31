// Package native_checkbox renders NativeCheckbox: the browser's own checkbox, drawn by
// the platform and coloured by a palette when given one.
//
// Use it where the platform's control is the point: a checkbox hidden by
// VisuallyHiddenOf and drawn by an indicator, or a sample of how native
// controls follow a theme's colour scheme. For a checkbox drawn by gomix,
// with a label and states, use Checkbox.
//
//	NativeCheckbox().Name("terms").Value("accepted").Required()
package native_checkbox

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
