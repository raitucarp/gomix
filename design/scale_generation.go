package design

// whiteTextContrast is the least contrast with white at which a solid
// fill keeps white text, as Radix's orange, teal and green do; on a
// lighter fill, such as amber or sand, text turns dark.
const whiteTextContrast = 2.5

// generatedScale is a colour scale worked out from one colour: twelve
// solid steps and twelve translucent ones, for light and for dark mode.
type generatedScale struct {
	light, lightAlpha, dark, darkAlpha [12]rgb
}

// generateScale works a scale out from color in OKLCH: each step takes the
// template's lightness, and chroma in the same proportion to the colour's
// as the template's is to its solid step, with the colour's hue. The
// colour itself is step 700 in both modes, and 800 keeps the template's
// distance from it.
func generateScale(color rgb) generatedScale {
	key := color.toOklch()
	var scale generatedScale
	scale.light = followTemplate(key, color, templateLight)
	scale.dark = followTemplate(key, color, templateDark)
	for index := range scaleKeys {
		scale.lightAlpha[index] = alphaOver(scale.light[index], lightBackground)
		scale.darkAlpha[index] = alphaOver(scale.dark[index], darkBackground)
	}
	return scale
}

// textGap is how much further from the page than the hover fill the
// first text step stays, in OKLCH lightness.
const textGap = 0.06

// followTemplate makes the twelve steps of one mode. The hover fill keeps
// the template's distance from the colour, and the first text step stays
// on the far side of it from the page, darker in light mode and lighter
// in dark mode, so text never comes out fainter than a fill.
func followTemplate(key oklch, color rgb, template [12]string) [12]rgb {
	var steps [12]rgb
	templateSolid := mustParse(template[solidStep]).toOklch()
	darkMode := mustParse(template[0]).toOklch().lightness < 0.5
	hover := 0.0
	for index := range scaleKeys {
		reference := mustParse(template[index]).toOklch()
		lightness := reference.lightness
		switch index {
		case solidStep + 1:
			lightness = clamp(key.lightness+reference.lightness-templateSolid.lightness, 0, 1)
			hover = lightness
		case solidStep + 2:
			if darkMode {
				lightness = max(lightness, min(hover+textGap, 0.95))
			} else {
				lightness = min(lightness, max(hover-textGap, 0.2))
			}
		}
		chroma := key.chroma * reference.chroma / templateSolid.chroma
		steps[index] = oklch{lightness: lightness, chroma: chroma, hue: key.hue}.displayable()
	}
	steps[solidStep] = rgb{color.red, color.green, color.blue, 1}
	return steps
}

// alphaOver finds the most transparent colour that, laid over background,
// looks like target: each channel is pushed to 0 or 1, and the alpha is
// the least that reaches the target in every channel.
func alphaOver(target rgb, background rgb) rgb {
	targets := []float64{target.red, target.green, target.blue}
	backgrounds := []float64{background.red, background.green, background.blue}
	alpha := 0.0
	for index := range targets {
		switch {
		case targets[index] > backgrounds[index]:
			alpha = max(alpha, (targets[index]-backgrounds[index])/(1-backgrounds[index]))
		case targets[index] < backgrounds[index]:
			alpha = max(alpha, (backgrounds[index]-targets[index])/backgrounds[index])
		}
	}
	if alpha == 0 {
		return rgb{target.red, target.green, target.blue, 0}
	}
	channel := func(index int) float64 {
		return clamp((targets[index]-backgrounds[index]*(1-alpha))/alpha, 0, 1)
	}
	return rgb{channel(0), channel(1), channel(2), alpha}
}

// mustParse reads a colour the package itself wrote.
func mustParse(text string) rgb {
	color, err := parseColor(text)
	if err != nil {
		panic(err)
	}
	return color
}
