package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs of playback controls, such as a carousel's autoplay button.
const (
	Play  Name = "play"
	Pause Name = "pause"
)

func init() {
	defaults[Play] = lu.LuPlay
	defaults[Pause] = lu.LuPause
}
