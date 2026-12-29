package ui

import "github.com/raitucarp/gomix/element"

// Palette names a colour scale of the theme, rendered as data-palette.
// Inside an element with a palette, the palette tokens (TokenPaletteSolid,
// TokenPaletteFg, ...) point at that scale, so one recipe serves every
// palette. Any colour the theme defines works, e.g. Palette("tomato").
type Palette string

const (
	PaletteGray   Palette = "gray"
	PaletteRed    Palette = "red"
	PaletteOrange Palette = "orange"
	PaletteYellow Palette = "yellow"
	PaletteGreen  Palette = "green"
	PaletteTeal   Palette = "teal"
	PaletteBlue   Palette = "blue"
	PaletteCyan   Palette = "cyan"
	PalettePurple Palette = "purple"
	PalettePink   Palette = "pink"
)

// DefaultPalette is the palette in effect where no element sets one.
const DefaultPalette = PaletteGray

// paletteAttribute is the attribute that selects a palette for a subtree.
const paletteAttribute = "data-palette"

// SetPalette sets the palette of el and everything inside it.
func SetPalette(el *element.HtmlElement, palette Palette) {
	el.AddAttribute(paletteAttribute, string(palette))
}
