package carousel

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("carousel", scripts) }

// carouselData is the data object of scripts/gomixCarousel.js, on the root.
const carouselData behavior.ScriptData = "gomixCarousel"

// The bind objects of gomixCarousel.
const (
	itemGroupBinding     behavior.ScriptBinding = "itemGroup"
	previousBinding      behavior.ScriptBinding = "previous"
	nextBinding          behavior.ScriptBinding = "next"
	indicatorBinding     behavior.ScriptBinding = "indicator"
	autoplayBinding      behavior.ScriptBinding = "autoplayTrigger"
	autoplayGlyphBinding behavior.ScriptBinding = "autoplayGlyph"
)

// The messages gomixCarousel says: the autoplay button's label, which
// follows whether the slides turn.
const (
	startRotationMessage behavior.ScriptMessage = "start-slide-rotation"
	stopRotationMessage  behavior.ScriptMessage = "stop-slide-rotation"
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
