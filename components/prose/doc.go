// Package prose styles rich content it does not build itself, such as an
// article rendered from Markdown or a CMS: Chakra UI's Prose.
//
// Its recipe is scoped to the prose element and styles the plain HTML
// inside it (headings, paragraphs, links, lists, quotations, code, tables,
// figures) with the theme's tokens, in sizes relative to the prose's own,
// so one Size option scales the whole article. Content parsed from HTML
// can be wrapped with CreateElementByNode and passed as a child.
//
//	Prose(
//		H2(Text("Getting started")),
//		P(Text("Install gomix, then write your first page.")),
//	).SizeLarge()
package prose

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
