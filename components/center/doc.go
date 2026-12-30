// Package center renders Center: an element that centres its children
// both ways. Square and Circle give it equal sides, for icons, counts and
// initials. Absolute positions it in the middle of its nearest positioned
// ancestor instead, for overlays, badges and loading indicators; the
// ancestor needs Relative().
//
//	Center(Text("3")).Circle(8)
//
//	Box(
//		Image(...),
//		Center(Text("Sold out")).AbsoluteBoth(),
//	).Style(Relative())
package center

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
