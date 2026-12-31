package socialcard

import "image/color"

// Style is how cards look: their size in pixels, their colours, and the
// stripe of colour along their foot, from its first colour on the left to
// its last on the right.
type Style struct {
	Width      int
	Height     int
	Background color.Color
	Ink        color.Color
	SoftInk    color.Color
	Accent     color.Color
	Stripe     []color.Color
	// JpegQuality is from 1 to 100, for Jpeg.
	JpegQuality int
}

// Standard is a light card the size link previews show large, 1200 by
// 630, with a stripe from sky through teal to mint.
func Standard() Style {
	return Style{
		Width:       1200,
		Height:      630,
		Background:  color.RGBA{0xf8, 0xfa, 0xfc, 0xff},
		Ink:         color.RGBA{0x0f, 0x17, 0x2a, 0xff},
		SoftInk:     color.RGBA{0x47, 0x55, 0x69, 0xff},
		Accent:      color.RGBA{0x0f, 0x76, 0x6e, 0xff},
		Stripe:      []color.Color{color.RGBA{0x0e, 0xa5, 0xe9, 0xff}, color.RGBA{0x14, 0xb8, 0xa6, 0xff}, color.RGBA{0x34, 0xd3, 0x99, 0xff}},
		JpegQuality: 88,
	}
}
