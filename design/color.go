package design

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// rgb is a colour in sRGB, each channel from 0 to 1, with its alpha.
type rgb struct {
	red, green, blue, alpha float64
}

// oklch is a colour in OKLCH: perceived lightness from 0 to 1, chroma, and
// hue in degrees.
type oklch struct {
	lightness, chroma, hue float64
}

// parseColor reads a CSS colour: #rgb, #rgba, #rrggbb, #rrggbbaa, rgb(),
// rgba(), oklch(), white, black or transparent.
func parseColor(text string) (rgb, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	switch text {
	case "white":
		return rgb{1, 1, 1, 1}, nil
	case "black":
		return rgb{0, 0, 0, 1}, nil
	case "transparent":
		return rgb{0, 0, 0, 0}, nil
	}
	if strings.HasPrefix(text, "#") {
		return parseHex(text[1:])
	}
	name, arguments, found := strings.Cut(text, "(")
	if !found || !strings.HasSuffix(arguments, ")") {
		return rgb{}, fmt.Errorf("design: %q is not a colour", text)
	}
	parts := colorArguments(strings.TrimSuffix(arguments, ")"))
	switch name {
	case "rgb", "rgba":
		return parseRgbFunction(parts, text)
	case "oklch":
		return parseOklchFunction(parts, text)
	}
	return rgb{}, fmt.Errorf("design: %q is not a colour gomix reads", text)
}

// parseHex reads the digits of a hex colour.
func parseHex(digits string) (rgb, error) {
	if len(digits) == 3 || len(digits) == 4 {
		var doubled strings.Builder
		for _, digit := range digits {
			doubled.WriteRune(digit)
			doubled.WriteRune(digit)
		}
		digits = doubled.String()
	}
	if len(digits) != 6 && len(digits) != 8 {
		return rgb{}, fmt.Errorf("design: #%s is not a hex colour", digits)
	}
	channels := make([]float64, 4)
	channels[3] = 1
	for index := 0; index < len(digits)/2; index++ {
		number, err := strconv.ParseUint(digits[index*2:index*2+2], 16, 8)
		if err != nil {
			return rgb{}, fmt.Errorf("design: #%s is not a hex colour", digits)
		}
		channels[index] = float64(number) / 255
	}
	return rgb{channels[0], channels[1], channels[2], channels[3]}, nil
}

// colorArguments splits the arguments of a colour function at commas,
// spaces and the slash before alpha.
func colorArguments(text string) []string {
	return strings.FieldsFunc(text, func(letter rune) bool {
		return letter == ',' || letter == ' ' || letter == '/'
	})
}

// parseRgbFunction reads rgb(r g b / a) or rgba(r, g, b, a).
func parseRgbFunction(parts []string, text string) (rgb, error) {
	if len(parts) != 3 && len(parts) != 4 {
		return rgb{}, fmt.Errorf("design: %q is not a colour", text)
	}
	channels := []float64{0, 0, 0, 1}
	for index, part := range parts {
		number, err := parseNumber(part, 255)
		if index == 3 {
			number, err = parseNumber(part, 1)
		}
		if err != nil {
			return rgb{}, fmt.Errorf("design: %q is not a colour", text)
		}
		if index < 3 {
			number /= 255
		}
		channels[index] = number
	}
	return rgb{channels[0], channels[1], channels[2], channels[3]}, nil
}

// parseOklchFunction reads oklch(l c h / a).
func parseOklchFunction(parts []string, text string) (rgb, error) {
	if len(parts) != 3 && len(parts) != 4 {
		return rgb{}, fmt.Errorf("design: %q is not a colour", text)
	}
	lightness, errLightness := parseNumber(parts[0], 1)
	chroma, errChroma := parseNumber(parts[1], 0.4)
	hue, errHue := strconv.ParseFloat(strings.TrimSuffix(parts[2], "deg"), 64)
	alpha := 1.0
	var errAlpha error
	if len(parts) == 4 {
		alpha, errAlpha = parseNumber(parts[3], 1)
	}
	if errLightness != nil || errChroma != nil || errHue != nil || errAlpha != nil {
		return rgb{}, fmt.Errorf("design: %q is not a colour", text)
	}
	color := oklch{lightness, chroma, hue}.toRgb()
	color.alpha = alpha
	return color, nil
}

// parseNumber reads a number, or a percentage of whole.
func parseNumber(text string, whole float64) (float64, error) {
	if percentage, isPercentage := strings.CutSuffix(text, "%"); isPercentage {
		number, err := strconv.ParseFloat(percentage, 64)
		return number / 100 * whole, err
	}
	return strconv.ParseFloat(text, 64)
}

// hex writes the colour as #rrggbb, or #rrggbbaa when it is not opaque.
func (color rgb) hex() string {
	channel := func(value float64) int { return int(math.Round(clamp(value, 0, 1) * 255)) }
	written := fmt.Sprintf("#%02x%02x%02x", channel(color.red), channel(color.green), channel(color.blue))
	if color.alpha < 1 {
		written += fmt.Sprintf("%02x", channel(color.alpha))
	}
	return written
}

// clamp keeps value between low and high.
func clamp(value float64, low float64, high float64) float64 {
	return math.Max(low, math.Min(high, value))
}

// linear turns a gamma-encoded sRGB channel into linear light.
func linear(channel float64) float64 {
	if channel <= 0.04045 {
		return channel / 12.92
	}
	return math.Pow((channel+0.055)/1.055, 2.4)
}

// encoded turns linear light into a gamma-encoded sRGB channel.
func encoded(channel float64) float64 {
	if channel <= 0.0031308 {
		return channel * 12.92
	}
	return 1.055*math.Pow(channel, 1/2.4) - 0.055
}

// toOklch converts the colour to OKLCH, as Björn Ottosson defines OKLab.
func (color rgb) toOklch() oklch {
	red, green, blue := linear(color.red), linear(color.green), linear(color.blue)
	long := math.Cbrt(0.4122214708*red + 0.5363325363*green + 0.0514459929*blue)
	medium := math.Cbrt(0.2119034982*red + 0.6806995451*green + 0.1073969566*blue)
	short := math.Cbrt(0.0883024619*red + 0.2817188376*green + 0.6299787005*blue)
	lightness := 0.2104542553*long + 0.7936177850*medium - 0.0040720468*short
	a := 1.9779984951*long - 2.4285922050*medium + 0.4505937099*short
	b := 0.0259040371*long + 0.7827717662*medium - 0.8086757660*short
	hue := math.Atan2(b, a) * 180 / math.Pi
	if hue < 0 {
		hue += 360
	}
	return oklch{lightness: lightness, chroma: math.Hypot(a, b), hue: hue}
}

// toRgb converts the colour to sRGB, which may fall outside the gamut:
// see inGamut.
func (color oklch) toRgb() rgb {
	radians := color.hue * math.Pi / 180
	a, b := color.chroma*math.Cos(radians), color.chroma*math.Sin(radians)
	long := color.lightness + 0.3963377774*a + 0.2158037573*b
	medium := color.lightness - 0.1055613458*a - 0.0638541728*b
	short := color.lightness - 0.0894841775*a - 1.2914855480*b
	long, medium, short = long*long*long, medium*medium*medium, short*short*short
	return rgb{
		red:   encoded(4.0767416621*long - 3.3077115913*medium + 0.2309699292*short),
		green: encoded(-1.2684380046*long + 2.6097574011*medium - 0.3413193965*short),
		blue:  encoded(-0.0041960863*long - 0.7034186147*medium + 1.7076147010*short),
		alpha: 1,
	}
}

// inGamut says whether every channel lies between 0 and 1.
func (color rgb) inGamut() bool {
	const margin = 0.0005
	for _, channel := range []float64{color.red, color.green, color.blue} {
		if channel < -margin || channel > 1+margin || math.IsNaN(channel) {
			return false
		}
	}
	return true
}

// displayable brings the colour into sRGB by lowering its chroma, keeping
// its lightness and hue, as CSS Color 4 maps a colour into a gamut.
func (color oklch) displayable() rgb {
	if converted := color.toRgb(); converted.inGamut() {
		return converted
	}
	low, high := 0.0, color.chroma
	for range 24 {
		middle := (low + high) / 2
		if (oklch{color.lightness, middle, color.hue}).toRgb().inGamut() {
			low = middle
		} else {
			high = middle
		}
	}
	return oklch{color.lightness, low, color.hue}.toRgb()
}

// luminance is the relative luminance of the colour, as WCAG defines it.
func (color rgb) luminance() float64 {
	return 0.2126*linear(color.red) + 0.7152*linear(color.green) + 0.0722*linear(color.blue)
}

// contrast is the WCAG contrast ratio of two colours.
func contrast(first rgb, second rgb) float64 {
	lighter, darker := first.luminance(), second.luminance()
	if darker > lighter {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}
