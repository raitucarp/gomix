package list

// Indicator is an icon drawn before an item in place of its marker.
type Indicator string

const (
	IndicatorCheck   Indicator = "check"
	IndicatorChevron Indicator = "chevron"
	IndicatorDot     Indicator = "dot"
	IndicatorPlus    Indicator = "plus"
	IndicatorMinus   Indicator = "minus"
	IndicatorClose   Indicator = "close"
	IndicatorStar    Indicator = "star"
	IndicatorInfo    Indicator = "info"
	IndicatorWarning Indicator = "warning"
	IndicatorSuccess Indicator = "success"
	IndicatorError   Indicator = "error"
)

// indicatorGlyphs maps each indicator to the glyph it draws.
var indicatorGlyphs = map[Indicator]GlyphName{
	IndicatorCheck:   GlyphCheck,
	IndicatorChevron: GlyphChevronRight,
	IndicatorDot:     GlyphDot,
	IndicatorPlus:    GlyphPlus,
	IndicatorMinus:   GlyphMinus,
	IndicatorClose:   GlyphClose,
	IndicatorStar:    GlyphStar,
	IndicatorInfo:    GlyphInfo,
	IndicatorWarning: GlyphWarning,
	IndicatorSuccess: GlyphSuccess,
	IndicatorError:   GlyphError,
}
