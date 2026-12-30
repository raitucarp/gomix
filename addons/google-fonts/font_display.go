package googlefonts

// FontDisplay is how text shows while the font downloads: the
// font-display of the stylesheet's font faces.
type FontDisplay string

const (
	// DisplayAuto leaves it to the browser.
	DisplayAuto FontDisplay = "auto"
	// DisplayBlock hides the text for a short while, then shows it in a
	// fallback font until the font arrives.
	DisplayBlock FontDisplay = "block"
	// DisplaySwap shows the text in a fallback font at once and swaps the
	// font in when it arrives.
	DisplaySwap FontDisplay = "swap"
	// DisplayFallback hides the text very briefly, then uses the font only
	// if it arrives soon.
	DisplayFallback FontDisplay = "fallback"
	// DisplayOptional uses the font only if it is almost immediately
	// available, such as from the cache.
	DisplayOptional FontDisplay = "optional"
)

// Display sets how text shows while the font downloads.
func (f *googleFont) Display(display FontDisplay) *googleFont {
	f.display = display
	return f
}

// DisplayAuto is Display(DisplayAuto).
func (f *googleFont) DisplayAuto() *googleFont { return f.Display(DisplayAuto) }

// DisplayBlock is Display(DisplayBlock).
func (f *googleFont) DisplayBlock() *googleFont { return f.Display(DisplayBlock) }

// DisplaySwap is Display(DisplaySwap).
func (f *googleFont) DisplaySwap() *googleFont { return f.Display(DisplaySwap) }

// DisplayFallback is Display(DisplayFallback).
func (f *googleFont) DisplayFallback() *googleFont { return f.Display(DisplayFallback) }

// DisplayOptional is Display(DisplayOptional).
func (f *googleFont) DisplayOptional() *googleFont { return f.Display(DisplayOptional) }
