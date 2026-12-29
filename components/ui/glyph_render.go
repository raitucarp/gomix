package ui

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// RenderGlyph draws a glyph as an SVG icon one em in size, hidden from
// assistive technology, e.g. as the icon of a button:
// Button(Text("Search")).StartIcon(RenderGlyph(GlyphSearch)). It honours
// ReplaceGlyph and returns nil for an unknown name.
func RenderGlyph(name GlyphName) *element.HtmlElement {
	return glyph.Render(name)
}
