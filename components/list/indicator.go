package list

import "github.com/raitucarp/gomix/components/ui"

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
var indicatorGlyphs = map[Indicator]ui.GlyphName{
	IndicatorCheck:   ui.GlyphCheck,
	IndicatorChevron: ui.GlyphChevronRight,
	IndicatorDot:     ui.GlyphDot,
	IndicatorPlus:    ui.GlyphPlus,
	IndicatorMinus:   ui.GlyphMinus,
	IndicatorClose:   ui.GlyphClose,
	IndicatorStar:    ui.GlyphStar,
	IndicatorInfo:    ui.GlyphInfo,
	IndicatorWarning: ui.GlyphWarning,
	IndicatorSuccess: ui.GlyphSuccess,
	IndicatorError:   ui.GlyphError,
}
