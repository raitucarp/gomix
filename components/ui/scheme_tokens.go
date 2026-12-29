package ui

import (
	"slices"

	"github.com/raitucarp/gomix/styles"
)

// SchemeTokens returns the semantic tokens and the default palette's
// tokens of light or dark mode as style props, for a subtree that forces
// one colour scheme whatever the reader's preference (see ThemeScope).
func SchemeTokens(dark bool) []styles.ApplyProp {
	var props []styles.ApplyProp
	for _, semantic := range semanticTokens {
		props = append(props, styles.CSSProperty(semantic.token.Property(), semantic.value(dark)))
	}
	return append(props, PaletteTokens(DefaultPalette, dark)...)
}

// PaletteTokens returns the tokens of palette in light or dark mode as
// style props.
func PaletteTokens(palette Palette, dark bool) []styles.ApplyProp {
	var props []styles.ApplyProp
	for _, paletteStep := range paletteSteps {
		props = append(props, styles.CSSProperty(paletteStep.token.Property(), step(string(palette), paletteStep.step, dark)))
	}
	contrast := fixed("white")
	if slices.Contains(lightPalettes, palette) {
		contrast = step("gray", 12, false)
	}
	return append(props, styles.CSSProperty(TokenPaletteContrast.Property(), contrast))
}

// PaletteAttribute is the attribute through which an element selects its
// palette, as SetPalette writes it.
const PaletteAttribute = paletteAttribute
