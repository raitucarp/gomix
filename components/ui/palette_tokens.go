package ui

import (
	"slices"
	"strings"
)

// lightPalettes are palettes whose solid fill is light in both modes, so
// text on it must be dark.
var lightPalettes = []Palette{"yellow", "amber", "lime", "mint", "sky"}

// paletteSteps maps each palette token to its scale step.
var paletteSteps = []struct {
	token Token
	step  int
}{
	{TokenPaletteSurfaceSoft, 3},
	{TokenPaletteSurfaceTint, 4},
	{TokenPaletteSurfaceStrong, 5},
	{TokenPaletteEdge, 7},
	{TokenPaletteHalo, 8},
	{TokenPaletteFill, 9},
	{TokenPaletteFillHover, 10},
	{TokenPaletteInk, 11},
}

// paletteDeclarations renders the palette tokens for palette in light or
// dark mode.
func paletteDeclarations(palette Palette, dark bool) string {
	var b strings.Builder
	for _, s := range paletteSteps {
		b.WriteString(s.token.Property() + ":" + step(string(palette), s.step, dark) + ";")
	}
	contrast := fixed("white")
	if slices.Contains(lightPalettes, palette) {
		contrast = step("gray", 12, false)
	}
	b.WriteString(TokenPaletteOnFill.Property() + ":" + contrast + ";")
	return b.String()
}

// paletteSelector selects the elements that set palette.
func paletteSelector(palette Palette) string {
	return "[" + paletteAttribute + `="` + string(palette) + `"]`
}
