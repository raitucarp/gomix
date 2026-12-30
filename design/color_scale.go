package design

import (
	"fmt"

	"github.com/raitucarp/gomix/theme"
)

// ScaleStep changes one step of a colour scale from the colour worked
// out for it; see LightStep and DarkStep.
type ScaleStep struct {
	key   int
	dark  bool
	color string
}

// LightStep sets step key (25, 50, 100 ... 900, 950) of a scale in light
// mode.
func LightStep(key int, color string) ScaleStep {
	return ScaleStep{key: key, color: color}
}

// DarkStep sets step key of a scale in dark mode.
func DarkStep(key int, color string) ScaleStep {
	return ScaleStep{key: key, dark: true, color: color}
}

// scaleRecord is what a design system keeps of a colour scale it made.
type scaleRecord struct {
	name  string
	color rgb
	scale generatedScale
	// lightFill says the solid steps are light, so text on them is dark.
	lightFill bool
}

// ColorScale adds a colour scale named name, worked out from one colour:
// twelve steps for light mode and twelve for dark mode, each also
// translucent, with color itself as step 700 in both. The scale works
// like the theme's own: Palette(name), BgColor of "name-100", and so on.
// Steps can be set by hand with LightStep and DarkStep. ColorScale panics
// if color is not a colour it reads (hex, rgb(), oklch()).
func ColorScale(name string, color string, steps ...ScaleStep) Param {
	parsed, err := parseColor(color)
	if err != nil {
		panic(err)
	}
	record := &scaleRecord{name: name, color: parsed, scale: generateScale(parsed)}
	record.lightFill = contrast(parsed, lightBackground) < whiteTextContrast
	return paramFunction(func(parts *parts) {
		parts.scales = append(parts.scales, record)
		parts.themeParams = append(parts.themeParams, record.themeParams(steps)...)
	})
}

// themeParams sets the scale's variables as the theme names them:
// name-700, name-alpha-700, name-dark-700 and name-dark-alpha-700.
func (record *scaleRecord) themeParams(steps []ScaleStep) []theme.ThemeParam {
	var params []theme.ThemeParam
	set := func(class string, color rgb) {
		params = append(params, theme.Variable(theme.Color, class, color.hex()))
	}
	for index, key := range scaleKeys {
		set(fmt.Sprintf("%s-%d", record.name, key), record.scale.light[index])
		set(fmt.Sprintf("%s-alpha-%d", record.name, key), record.scale.lightAlpha[index])
		set(fmt.Sprintf("%s-dark-%d", record.name, key), record.scale.dark[index])
		set(fmt.Sprintf("%s-dark-alpha-%d", record.name, key), record.scale.darkAlpha[index])
	}
	for _, step := range steps {
		class := fmt.Sprintf("%s-%d", record.name, step.key)
		if step.dark {
			class = fmt.Sprintf("%s-dark-%d", record.name, step.key)
		}
		params = append(params, theme.Variable(theme.Color, class, step.color))
	}
	return params
}
