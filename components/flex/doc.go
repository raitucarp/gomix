// Package flex renders Flex: a flexbox row or column of children, with the
// direction, alignment, justification, wrapping and gaps as typed options.
//
//	Flex(
//		Text("Inbox"),
//		Text("12 unread"),
//	).JustifyBetween().AlignCenter().Gap(4)
package flex

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
