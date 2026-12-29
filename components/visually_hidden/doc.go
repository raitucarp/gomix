// Package visuallyhidden hides content from sight while keeping it for
// assistive technology: Chakra UI's VisuallyHidden, the familiar
// screen-reader-only pattern.
//
// Use it for labels a sighted reader gets from context, such as the name
// of an icon-only button. A focusable visually hidden element appears
// while it, or something inside it, has focus.
//
//	IconButton(
//		GlyphRender(GlyphClose),
//		VisuallyHidden(Text("Close the dialog")),
//	)
//
// VisuallyHiddenOf hides an existing element in place instead of wrapping
// it, for a native input styled through its label.
package visuallyhidden

//gomix:alias VisuallyHidden

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
