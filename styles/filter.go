package styles

import (
	"github.com/raitucarp/gomix/value"
)

// FilterNone removes every filter of the element.
func FilterNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): "none",
		}
	}
}

// Filter sets the whole filter of the element to val, in the place of the
// filters the other utilities compose.
func Filter(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(filterProp): val.Value(),
		}
	}
}

func BlurXs() ApplyProp  { return setFilterOf(blurFilterProp, themeBlurOf("xs")) }
func BlurSm() ApplyProp  { return setFilterOf(blurFilterProp, themeBlurOf("sm")) }
func BlurMd() ApplyProp  { return setFilterOf(blurFilterProp, themeBlurOf("md")) }
func BlurLg() ApplyProp  { return setFilterOf(blurFilterProp, themeBlurOf("lg")) }
func BlurXl() ApplyProp  { return setFilterOf(blurFilterProp, themeBlurOf("xl")) }
func Blur2xl() ApplyProp { return setFilterOf(blurFilterProp, themeBlurOf("2xl")) }
func Blur3xl() ApplyProp { return setFilterOf(blurFilterProp, themeBlurOf("3xl")) }

// BlurNone removes the blur, and keeps the other filters.
func BlurNone() ApplyProp {
	return setFilter(blurFilterProp, filterFunctionNotSet)
}

func Blur(val value.Value) ApplyProp {
	return setFilter(blurFilterProp, "blur("+val.Value()+")")
}

func Brightness(val any) ApplyProp {
	return setFilter(brightnessFilterProp, amountFilter("brightness", val))
}

func Contrast(val any) ApplyProp {
	return setFilter(contrastFilterProp, amountFilter("contrast", val))
}

func Grayscale(val ...any) ApplyProp {
	return setFilter(grayscaleFilterProp, fullAmountFilter("grayscale", val))
}

func HueRotate(val any) ApplyProp {
	return setFilter(hueRotateFilterProp, "hue-rotate("+degreesOf(val)+")")
}

func Invert(val ...any) ApplyProp {
	return setFilter(invertFilterProp, fullAmountFilter("invert", val))
}

func Saturate(val any) ApplyProp {
	return setFilter(saturateFilterProp, amountFilter("saturate", val))
}

func Sepia(val ...any) ApplyProp {
	return setFilter(sepiaFilterProp, fullAmountFilter("sepia", val))
}
