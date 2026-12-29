// Package blockquote renders a quotation from another source, with its
// attribution: Chakra UI's Blockquote.
//
// The quotation is a figure holding a native blockquote and a figcaption,
// the HTML pattern that ties the words to who said them.
//
//	Blockquote(
//		BlockquoteContent(Text("Simplicity is prerequisite for reliability.")),
//		BlockquoteCaption(Cite(Text("Edsger W. Dijkstra"))),
//	).VariantSolid().PaletteTeal()
package blockquote

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
