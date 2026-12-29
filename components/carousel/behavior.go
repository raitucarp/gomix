package carousel

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("carousel", scripts) }

// carouselData is the data object of scripts/gomixCarousel.js, on the root.
const carouselData ComponentData = "gomixCarousel"

// The bind objects of gomixCarousel.
const (
	itemGroupBinding     ComponentBinding = "itemGroup"
	previousBinding      ComponentBinding = "previous"
	nextBinding          ComponentBinding = "next"
	indicatorBinding     ComponentBinding = "indicator"
	autoplayBinding      ComponentBinding = "autoplayTrigger"
	autoplayGlyphBinding ComponentBinding = "autoplayGlyph"
)

// carouselOptions is the options object gomixCarousel takes.
type carouselOptions struct {
	Count         int  `json:"count"`
	SlidesPerPage int  `json:"slidesPerPage"`
	Loop          bool `json:"loop,omitempty"`
	// Autoplay is the time each slide shows, in milliseconds; zero turns
	// autoplay off.
	Autoplay int64 `json:"autoplay,omitempty"`
}
