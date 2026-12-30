package selectbox

import (
	"net/url"
	"strings"
)

// checkmarkStyle draws the native picker's mark for the chosen option with
// the select's own check glyph, the one the scripted picker shows, instead
// of the browser's text tick. The glyph becomes a mask over a square of the
// text's colour one em wide, so it takes the option's colour, and it sits
// at the end of the option, where the scripted picker puts it.
var checkmarkStyle = []ApplyProp{
	Content(Literal(`""`)), OrderLast(), MsAuto(),
	SizeBy(ValueEm(1)), FlexNone(), BgCurrent(),
	Mask(Url(checkGlyphImage())), MaskContain(), MaskNoRepeat(), MaskCenter(),
}

// checkGlyphImage is the check glyph as an image address: its SVG, every
// character a URL could misread percent-encoded, so the address needs no
// quotes in CSS.
func checkGlyphImage() string {
	svg := GlyphRender(GlyphCheck).Render()
	return "data:image/svg+xml," + strings.ReplaceAll(url.QueryEscape(svg), "+", "%20")
}
