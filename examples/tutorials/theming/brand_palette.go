package theming

import "strconv"

// PaletteBrand is the app's own palette. Like the built-in palettes it is
// a 12-step colour scale, so every palette token (TokenPaletteFill,
// TokenPaletteInk, ...) works with it.
const PaletteBrand Palette = "brand"

// scaleKeys are the theme's names for the 12 steps of a colour scale:
// steps 1 and 2 are backgrounds, 3 to 5 component backgrounds, 6 to 8
// borders, 9 and 10 solid fills, 11 and 12 text.
var scaleKeys = []int{25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// brandLight and brandDark are the brand scale in light and dark mode,
// step by step, made of Open Props' indigo. In dark mode the backgrounds
// are the darkest indigos and the text the lightest.
var (
	brandLight = []OpenPropsToken{
		OpenPropsIndigo0, OpenPropsIndigo1, OpenPropsIndigo2, OpenPropsIndigo3,
		OpenPropsIndigo4, OpenPropsIndigo5, OpenPropsIndigo6, OpenPropsIndigo7,
		OpenPropsIndigo7, OpenPropsIndigo8, OpenPropsIndigo10, OpenPropsIndigo12,
	}
	brandDark = []OpenPropsToken{
		OpenPropsIndigo12, OpenPropsIndigo11, OpenPropsIndigo10, OpenPropsIndigo9,
		OpenPropsIndigo9, OpenPropsIndigo8, OpenPropsIndigo7, OpenPropsIndigo6,
		OpenPropsIndigo7, OpenPropsIndigo6, OpenPropsIndigo3, OpenPropsIndigo1,
	}
)

// brandPalette defines the brand scale as theme colours: brand-25 to
// brand-950 for light mode, brand-dark-25 to brand-dark-950 for dark mode.
func brandPalette() []ThemeParam {
	var parameters []ThemeParam
	for index, key := range scaleKeys {
		step := strconv.Itoa(key)
		parameters = append(parameters,
			ThemeVariable(ThemeColor, "brand-"+step, brandLight[index].Value()),
			ThemeVariable(ThemeColor, "brand-dark-"+step, brandDark[index].Value()),
		)
	}
	return parameters
}
