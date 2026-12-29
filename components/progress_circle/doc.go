// Package progress_circle renders a ring showing how far a task has got:
// Chakra UI's ProgressCircle.
//
// The ring is an SVG drawn on the server; the element around it has the
// progressbar role and its value. Without a value it is indeterminate and
// spins.
//
//	ProgressCircle(ProgressCircleValueText()).Value(70).SizeLarge().PaletteGreen()
package progress_circle

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
