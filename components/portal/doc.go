// Package portal moves content to the end of the page body, or into
// another element, while it keeps the Alpine state of the place it is
// written: Chakra UI's Portal, drawn with Alpine's x-teleport.
//
// Use it for content that must escape a parent that clips or stacks it,
// such as a toast region or a floating panel. Dialogs and popovers need
// no portal: the browser's top layer already lifts them.
//
//	Portal(toastRegion())
//	Portal(banner()).Container("#announcements")
//
// The content moves once Alpine starts, so a portal needs ui.Use().
package portal

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,addons/alpinejs -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
