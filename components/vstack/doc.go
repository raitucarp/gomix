// Package vstack renders VStack: a Stack laid out as a column, its
// children centred horizontally.
//
//	VStack(
//		Text("No messages"),
//		Text("New messages show up here."),
//	).Gap(2)
package vstack

//gomix:alias VStack

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/stack -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
