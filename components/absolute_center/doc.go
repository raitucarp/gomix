// Package absolute_center renders AbsoluteCenter: an element positioned
// in the middle of its nearest positioned ancestor, horizontally,
// vertically or both, for overlays, badges and loading indicators. The
// parent needs Relative().
//
//	Box(
//		Image(...),
//		AbsoluteCenter(Text("Sold out")),
//	).Style(Relative())
package absolute_center

//gomix:alias AbsoluteCenter

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
