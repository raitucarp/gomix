package selectbox

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
	"net/url"
	"strings"
)

// glyphImage is a glyph as an image address: its SVG, every character a
// URL could misread percent-encoded, so the address needs no quotes in
// CSS. The native picker's pseudo-elements draw glyphs this way, since
// they cannot hold an element.
func glyphImage(name ui.GlyphName) string {
	svg := glyph.Render(name).Render()
	return "data:image/svg+xml," + strings.ReplaceAll(url.QueryEscape(svg), "+", "%20")
}

// glyphMaskStyle replaces a pseudo-element's own content with a glyph: an
// em-wide square of the text's colour, masked by the glyph, so it takes
// the colour of the text around it.
func glyphMaskStyle(name ui.GlyphName) []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.Content(value.Literal(`""`)), styles.SizeBy(value.Em(1)), styles.FlexNone(), styles.BgCurrent(),
		glyphMask(name), styles.MaskContain(), styles.MaskNoRepeat(), styles.MaskCenter(),
	}
}

// glyphMask masks an element with a glyph drawn when the recipe's CSS is
// compiled rather than when the package loads, so a glyph an app replaces
// with ReplaceGlyph shows in the native picker as it does in the scripted
// one: the compiled CSS is kept only until a glyph is replaced.
func glyphMask(name ui.GlyphName) styles.ApplyProp {
	return func(style *styles.Style) styles.StyleProp {
		return styles.Mask(value.Url(glyphImage(name)))(style)
	}
}
