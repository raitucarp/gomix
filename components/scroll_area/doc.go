// Package scroll_area renders ScrollArea: a region that scrolls its
// content natively, with a thin scrollbar in the theme's colours, space
// kept for the scrollbar so content does not shift, and keyboard
// scrolling once focused. No script runs.
//
//	ScrollArea(
//		Text("Version 2.4 adds ..."),
//	).MaxHeight(64).Label("Release notes")
package scroll_area

//gomix:alias ScrollArea

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
