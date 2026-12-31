package carousel

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("carousel", scripts) }

// carouselData is the data object of scripts/gomixCarousel.js, on the root.
const carouselData ScriptData = "gomixCarousel"

// The bind objects of gomixCarousel.
const (
	itemGroupBinding     ScriptBinding = "itemGroup"
	previousBinding      ScriptBinding = "previous"
	nextBinding          ScriptBinding = "next"
	indicatorBinding     ScriptBinding = "indicator"
	autoplayBinding      ScriptBinding = "autoplayTrigger"
	autoplayGlyphBinding ScriptBinding = "autoplayGlyph"
)

// The messages gomixCarousel says: the autoplay button's label, which
// follows whether the slides turn.
const (
	startRotationMessage ScriptMessage = "start-slide-rotation"
	stopRotationMessage  ScriptMessage = "stop-slide-rotation"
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
