// Package spinner renders a small rotating ring that shows something is in
// progress: Chakra UI's Spinner.
//
// The spinner announces itself as a status with an accessible label, which
// defaults to "Loading". Inside another control that already says it is
// busy, such as a loading button, the control hides it from assistive
// technology.
//
//	Spinner().SizeLarge().PaletteBlue().Label("Loading orders")
package spinner

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
