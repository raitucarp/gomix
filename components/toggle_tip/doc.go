// Package toggle_tip renders a small info button that shows a short tip
// when pressed: the toggletip of Open UI's popover research. It looks
// like a tooltip but works like a popover, so it also works on touch
// screens and the tip can be read by keyboard users.
//
// The tip is a native popover opened by its button through
// popovertarget. It closes on Escape, on a click outside it or when the
// button is pressed again, and is placed with CSS anchor positioning. It
// follows its button in the document, so assistive technology reads it
// right after the button.
//
//	ToggleTip("storage-tip",
//		ToggleTipTrigger(),
//		ToggleTipContent(Text("Storage is shared by all your devices.")),
//	).ShowArrow()
package toggle_tip

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/popover,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
