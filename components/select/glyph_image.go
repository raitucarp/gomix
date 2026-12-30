package selectbox

import (
	"net/url"
	"strings"
)

// glyphImage is a glyph as an image address: its SVG, every character a
// URL could misread percent-encoded, so the address needs no quotes in
// CSS. The native picker's pseudo-elements draw glyphs this way, since
// they cannot hold an element.
func glyphImage(name GlyphName) string {
	svg := GlyphRender(name).Render()
	return "data:image/svg+xml," + strings.ReplaceAll(url.QueryEscape(svg), "+", "%20")
}

// glyphMaskStyle replaces a pseudo-element's own content with a glyph: an
// em-wide square of the text's colour, masked by the glyph, so it takes
// the colour of the text around it.
func glyphMaskStyle(name GlyphName) []ApplyProp {
	return []ApplyProp{
		Content(Literal(`""`)), SizeBy(ValueEm(1)), FlexNone(), BgCurrent(),
		Mask(Url(glyphImage(name))), MaskContain(), MaskNoRepeat(), MaskCenter(),
	}
}
