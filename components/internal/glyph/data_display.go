package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs the data display components draw: the avatar's fallback
// figure, the stat's trend arrows and the image's fallback picture.
const (
	User      Name = "user"
	TrendUp   Name = "trend-up"
	TrendDown Name = "trend-down"
	ImageOff  Name = "image-off"
)

func init() {
	defaults[User] = lu.LuUser
	defaults[TrendUp] = lu.LuTrendingUp
	defaults[TrendDown] = lu.LuTrendingDown
	defaults[ImageOff] = lu.LuImageOff
}
