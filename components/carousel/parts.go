package carousel

// The parts of a carousel, each a class and data-part on its element.
const (
	partItemGroup       = "item-group"
	partItem            = "item"
	partControl         = "control"
	partPrevTrigger     = "prev-trigger"
	partNextTrigger     = "next-trigger"
	partIndicatorGroup  = "indicator-group"
	partIndicator       = "indicator"
	partAutoplayTrigger = "autoplay-trigger"
	partAutoplayGlyph   = "autoplay-glyph"
)

// The custom properties a carousel is sized by: how many slides show at
// once, and the space between them.
const (
	slidesPerPageName = "gomix-carousel-slides"
	spacingName       = "gomix-carousel-spacing"
)
