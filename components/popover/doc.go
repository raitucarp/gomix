// Package popover renders content in a box that floats next to its
// trigger: Open UI's popover, for small forms, details and pickers
// that do not block the page.
//
// The content is a native popover (the popover attribute) opened by its
// trigger through popovertarget, so it opens, closes on Escape or a click
// outside, and returns focus with no script. CSS anchor positioning puts
// it next to the trigger, flipping it to the other side when there is no
// room; browsers without anchor positioning get the shared anchor
// behaviour.
//
//	Popover("share",
//		PopoverTrigger(Text("Share")),
//		PopoverContent(
//			PopoverArrow(),
//			PopoverHeader(PopoverTitle(Text("Share this page"))),
//			PopoverBody(Text("Anyone with the link can view it.")),
//			PopoverCloseTrigger(),
//		),
//	).PlacementBottomStart().SizeSmall()
package popover

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
