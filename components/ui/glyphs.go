package ui

import "github.com/raitucarp/gomix/components/internal/glyph"

// GlyphName names one of the small icons components draw.
type GlyphName = glyph.Name

// GlyphIcon returns a new copy of an icon, like the functions of the icon
// modules (LuCheck, FaCheck, ...).
type GlyphIcon = glyph.Icon

// The glyphs components draw. Lucide icons are drawn by default.
const (
	GlyphChevronDown  = glyph.ChevronDown
	GlyphChevronUp    = glyph.ChevronUp
	GlyphChevronLeft  = glyph.ChevronLeft
	GlyphChevronRight = glyph.ChevronRight
	GlyphCheck        = glyph.Check
	GlyphClose        = glyph.Close
	GlyphMinus        = glyph.Minus
	GlyphPlus         = glyph.Plus
	GlyphDot          = glyph.Dot
	GlyphCalendar     = glyph.Calendar
	GlyphEye          = glyph.Eye
	GlyphEyeOff       = glyph.EyeOff
	GlyphSearch       = glyph.Search
	GlyphInfo         = glyph.Info
	GlyphWarning      = glyph.Warning
	GlyphError        = glyph.Error
	GlyphSuccess      = glyph.Success
	GlyphCopy         = glyph.Copy
	GlyphMore         = glyph.More
	GlyphGrip         = glyph.Grip
	GlyphStar         = glyph.Star
	GlyphUpload       = glyph.Upload
	GlyphMenu         = glyph.Menu
	GlyphSpinner      = glyph.Spinner
)

// ReplaceGlyph makes every component draw icon in place of a glyph, e.g.
// ReplaceGlyph(GlyphChevronDown, FaChevronDown) to use Font Awesome's.
func ReplaceGlyph(name GlyphName, icon GlyphIcon) {
	glyph.Replace(name, icon)
}
