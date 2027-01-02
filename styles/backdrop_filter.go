package styles

import (
	"github.com/raitucarp/gomix/value"
)

// BackdropFilterNone removes every backdrop filter of the element.
func BackdropFilterNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): "none",
		}
	}
}

// BackdropFilter sets the whole backdrop filter of the element to val, in
// the place of the backdrop filters the other utilities compose.
func BackdropFilter(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(backdropFilterProp): val.Value(),
		}
	}
}

func BackdropBlurXs() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("xs"))
}
func BackdropBlurSm() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("sm"))
}
func BackdropBlurMd() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("md"))
}
func BackdropBlurLg() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("lg"))
}
func BackdropBlurXl() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("xl"))
}
func BackdropBlur2xl() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("2xl"))
}
func BackdropBlur3xl() ApplyProp {
	return setBackdropFilterOf(backdropBlurFilterProp, themeBlurOf("3xl"))
}

// BackdropBlurNone removes the backdrop blur, and keeps the other backdrop
// filters.
func BackdropBlurNone() ApplyProp {
	return setBackdropFilter(backdropBlurFilterProp, filterFunctionNotSet)
}

func BackdropBlur(val value.Value) ApplyProp {
	return setBackdropFilter(backdropBlurFilterProp, "blur("+val.Value()+")")
}

func BackdropBrightness(val any) ApplyProp {
	return setBackdropFilter(backdropBrightnessFilterProp, amountFilter("brightness", val))
}

func BackdropContrast(val any) ApplyProp {
	return setBackdropFilter(backdropContrastFilterProp, amountFilter("contrast", val))
}

func BackdropGrayscale(val ...any) ApplyProp {
	return setBackdropFilter(backdropGrayscaleFilterProp, fullAmountFilter("grayscale", val))
}

func BackdropHueRotate(val any) ApplyProp {
	return setBackdropFilter(backdropHueRotateFilterProp, "hue-rotate("+degreesOf(val)+")")
}

func BackdropInvert(val ...any) ApplyProp {
	return setBackdropFilter(backdropInvertFilterProp, fullAmountFilter("invert", val))
}

func BackdropSaturate(val any) ApplyProp {
	return setBackdropFilter(backdropSaturateFilterProp, amountFilter("saturate", val))
}

func BackdropSepia(val ...any) ApplyProp {
	return setBackdropFilter(backdropSepiaFilterProp, fullAmountFilter("sepia", val))
}
