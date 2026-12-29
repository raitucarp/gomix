// Package group renders Group: controls side by side as one unit, such as
// a row of buttons. Attached groups join their children into one block
// with shared borders and corners only at the ends.
//
//	Group(
//		Button(Text("Day")),
//		Button(Text("Week")),
//		Button(Text("Month")),
//	).Attached().Label("Calendar view")
package group

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
