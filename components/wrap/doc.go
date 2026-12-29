// Package wrap renders Wrap: children side by side with even gaps, moving
// onto a new line whenever the row is full, as tags or filter chips do.
//
//	Wrap(
//		Text("Go"), Text("HTML"), Text("CSS"), Text("Alpine.js"),
//	).Gap(2).JustifyCenter()
package wrap

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
