package guide

import "strconv"

// PaletteJungle is a palette the theming guide adds to its theme. Any
// colour scale the theme defines can be a palette.
const PaletteJungle Palette = "jungle"

// themingGuideTheme is the theme of the theming guide's page: every Open
// Props token, and the jungle palette.
func themingGuideTheme() []ThemeParam {
	return append(OpenPropsParams(), jungleScale()...)
}

// paletteSteps are the theme's names for the 12 steps of a colour scale:
// steps 1 and 2 are backgrounds, 3 to 5 component backgrounds, 6 to 8
// borders, 9 and 10 solid fills, 11 and 12 text.
var paletteSteps = []int{25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// jungleLight and jungleDark are the jungle scale, step by step, in light
// and dark mode, made of Open Props' jungle colours: in dark mode the
// backgrounds are the darkest shades and the text the lightest.
var (
	jungleLight = []OpenPropsToken{
		OpenPropsJungle0, OpenPropsJungle1, OpenPropsJungle2, OpenPropsJungle3,
		OpenPropsJungle4, OpenPropsJungle5, OpenPropsJungle6, OpenPropsJungle7,
		OpenPropsJungle8, OpenPropsJungle9, OpenPropsJungle10, OpenPropsJungle12,
	}
	jungleDark = []OpenPropsToken{
		OpenPropsJungle12, OpenPropsJungle11, OpenPropsJungle10, OpenPropsJungle9,
		OpenPropsJungle9, OpenPropsJungle8, OpenPropsJungle7, OpenPropsJungle6,
		OpenPropsJungle7, OpenPropsJungle6, OpenPropsJungle3, OpenPropsJungle1,
	}
)

// jungleScale defines the jungle scale as theme colours: jungle-25 to
// jungle-950 for light mode and jungle-dark-25 to jungle-dark-950 for
// dark mode, the names the palette tokens read.
func jungleScale() []ThemeParam {
	var parameters []ThemeParam
	for index, step := range paletteSteps {
		name := strconv.Itoa(step)
		parameters = append(parameters,
			ThemeVariable(ThemeColor, "jungle-"+name, jungleLight[index].Value()),
			ThemeVariable(ThemeColor, "jungle-dark-"+name, jungleDark[index].Value()),
		)
	}
	return parameters
}
