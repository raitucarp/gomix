// Package tooltip renders a short text label that appears while the user
// hovers or focuses an element: Chakra UI's Tooltip and Open UI's
// tooltip.
//
// The label is a hint popover (popover="hint"), which closes other hints
// only, and describes its trigger through aria-describedby. It shows after
// a short delay on hover and at once on focus, stays while the pointer is
// over it, and hides on Escape, through the shared interest behaviour. CSS
// anchor positioning places it.
//
//	Tooltip("save-hint",
//		TooltipTrigger(Text("Save")),
//		TooltipContent(Text("Saves a draft")),
//	).PlacementTop().ShowArrow()
package tooltip

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/popover -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
