// Package native_radio renders NativeRadio: the browser's own radio button, drawn by
// the platform and coloured by a palette when given one.
//
// Use it where the platform's control is the point: a radio button hidden by
// VisuallyHiddenOf and drawn by an indicator, or a sample of how native
// controls follow a theme's colour scheme. For a radio button drawn by gomix,
// with a label and states, use Radio.
//
//	NativeRadio().Name("shipping").Value("express").Checked()
package native_radio

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
