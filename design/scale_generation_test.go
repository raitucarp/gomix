package design

import (
	"math"
	"testing"
)

// The colour a scale is made from is its step 700 in both modes; light
// steps darken from 25 to 950 and dark steps lighten; every step fits
// sRGB.
func TestGenerateScale(t *testing.T) {
	for _, text := range []string{"#0e7490", "#e54d2e", "#ffe629", "#6e56cf", "#8d8d8d"} {
		scale := generateScale(mustParse(text))
		if scale.light[solidStep].hex() != text || scale.dark[solidStep].hex() != text {
			t.Errorf("%s: step 700 is %s and %s", text, scale.light[solidStep].hex(), scale.dark[solidStep].hex())
		}
		for index := range scaleKeys {
			if !scale.light[index].inGamut() || !scale.dark[index].inGamut() {
				t.Errorf("%s: step %d outside sRGB", text, scaleKeys[index])
			}
		}
		for index := 1; index < solidStep; index++ {
			if scale.light[index].toOklch().lightness > scale.light[index-1].toOklch().lightness+0.001 {
				t.Errorf("%s: light step %d is lighter than the step before", text, scaleKeys[index])
			}
			if scale.dark[index].toOklch().lightness < scale.dark[index-1].toOklch().lightness-0.001 {
				t.Errorf("%s: dark step %d is darker than the step before", text, scaleKeys[index])
			}
		}
	}
}

// Made from the template's own solid colour, a scale comes out close to
// the template.
func TestGenerateScaleFollowsTemplate(t *testing.T) {
	scale := generateScale(mustParse(templateLight[solidStep]))
	for index := range scaleKeys {
		for _, mode := range []struct {
			made     rgb
			template string
		}{{scale.light[index], templateLight[index]}, {scale.dark[index], templateDark[index]}} {
			want := mustParse(mode.template).toOklch()
			got := mode.made.toOklch()
			if math.Abs(got.lightness-want.lightness) > 0.02 || math.Abs(got.chroma-want.chroma) > 0.03 {
				t.Errorf("step %d: made %s, template %s", scaleKeys[index], mode.made.hex(), mode.template)
			}
		}
	}
}

// A translucent step laid over its background looks like the solid step.
func TestAlphaOver(t *testing.T) {
	for _, background := range []rgb{lightBackground, darkBackground} {
		for _, text := range []string{"#e6f4fe", "#0d2847", "#0090ff", "#fbfdff"} {
			target := mustParse(text)
			translucent := alphaOver(target, background)
			blend := func(channel, under float64) float64 {
				return channel*translucent.alpha + under*(1-translucent.alpha)
			}
			laid := rgb{blend(translucent.red, background.red), blend(translucent.green, background.green), blend(translucent.blue, background.blue), 1}
			if laid.hex() != text {
				t.Errorf("%s over %s looks like %s", text, background.hex(), laid.hex())
			}
		}
	}
}

// The first text step lies beyond the hover fill from the page: darker in
// light mode, lighter in dark mode, whatever the colour's lightness.
func TestTextStepBeyondFill(t *testing.T) {
	for _, text := range []string{"#0e7490", "#003049", "#e54d2e", "#30a46c", "#6e56cf"} {
		scale := generateScale(mustParse(text))
		hover, textStep := solidStep+1, solidStep+2
		if scale.light[textStep].toOklch().lightness >= scale.light[hover].toOklch().lightness {
			t.Errorf("%s: light text %s is not darker than hover %s", text, scale.light[textStep].hex(), scale.light[hover].hex())
		}
		if scale.dark[textStep].toOklch().lightness <= scale.dark[hover].toOklch().lightness {
			t.Errorf("%s: dark text %s is not lighter than hover %s", text, scale.dark[textStep].hex(), scale.dark[hover].hex())
		}
		if ratio := contrast(scale.light[textStep], lightBackground); ratio < 4.5 {
			t.Errorf("%s: light text %s reads at %.1f to 1", text, scale.light[textStep].hex(), ratio)
		}
	}
}

// Text on a solid fill stays white on fills as dark as Radix's orange and
// teal, and turns dark on lighter ones such as amber and sand.
func TestLightFill(t *testing.T) {
	for text, light := range map[string]bool{
		"#f76b15": false, "#12a594": false, "#0090ff": false, "#0e7490": false,
		"#ffc53d": true, "#d6a34b": true, "#ffe629": true, "#7ce2fe": true,
	} {
		if got := contrast(mustParse(text), lightBackground) < whiteTextContrast; got != light {
			t.Errorf("%s: light fill %v, want %v", text, got, light)
		}
	}
}
