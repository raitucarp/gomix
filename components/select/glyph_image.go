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
		glyphMask(name), MaskContain(), MaskNoRepeat(), MaskCenter(),
	}
}

// glyphMask masks an element with a glyph drawn when the recipe's CSS is
// compiled, for each page, rather than when the package loads, so a glyph
// an app replaces with ReplaceGlyph shows in the native picker as it does
// in the scripted one.
func glyphMask(name GlyphName) ApplyProp {
	return func(style *CssStyle) StyleProp {
		return Mask(Url(glyphImage(name)))(style)
	}
}
