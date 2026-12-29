// Package hstack renders HStack: a Stack laid out as a row, its children
// centred vertically.
//
//	HStack(
//		Text("Ada Lovelace"),
//		Text("Admin"),
//	).Gap(3)
package hstack

//gomix:alias HStack

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/stack -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
