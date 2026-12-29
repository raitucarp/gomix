// Package link renders a hyperlink: Chakra UI's Link.
//
// A link is a native anchor, so it keeps the browser's behaviour: middle
// click, the context menu, and visited state. External opens it in a new
// tab, safely, and says so to every reader.
//
//	Link(Text("Read the guide")).Href("/guides/styling").VariantUnderlined()
package link

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
