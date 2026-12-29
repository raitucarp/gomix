// Package timeline renders events in the order they happened, joined by a
// line: Chakra UI's Timeline.
//
// A timeline is an ordered list. Each item has an indicator on the line,
// such as a dot, an icon or a number, and content: a title and a
// description. Content can also sit before the line, and Alternating puts
// each item's content on the other side from the last.
//
//	Timeline(
//		TimelineItem(
//			TimelineIndicator(Icon(LuPackage())),
//			TimelineContent(
//				TimelineTitle(Text("Order shipped")),
//				TimelineDescription(Text("12 March, 09:40")),
//			),
//		),
//	).VariantSubtle().PaletteGreen()
package timeline

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
