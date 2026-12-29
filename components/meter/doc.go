// Package meter renders a gauge of a value within a known range, such as
// disk usage or password strength: Open UI's meter and the native meter
// element.
//
// The gauge is a native meter element: assistive technology reads its
// value, and the browser judges it against Low, High and Optimum. An
// optimal value takes the palette's colour, a worse one the warning
// colour, the worst the error colour.
//
//	Meter(
//		MeterLabel(Text("Storage")),
//		MeterValueText(Text("75 of 100 GB")),
//	).Value(75).High(90).Low(20).Optimum(10)
package meter

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
