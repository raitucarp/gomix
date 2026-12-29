// Package progress renders a bar showing how far a task has got: Chakra
// UI's Progress and the native progress element.
//
// The bar is a native progress element, so assistive technology reads its
// value with no ARIA. Without a value it is indeterminate. A label and a
// value text sit above the bar.
//
//	Progress(
//		ProgressLabel(Text("Uploading")),
//		ProgressValueText(),
//	).Value(42).PaletteBlue().Striped()
package progress

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
