package styles

import (
	"fmt"
	"strings"
)

// The filters of the utilities, as in Tailwind CSS: the blur, brightness,
// contrast, grayscale, hue rotation, inversion, saturation, sepia and drop
// shadow utilities each keep their filter function in a custom property,
// and every one of them writes the filter from all of them, in that order,
// so BlurSm and DropShadowMd no longer overwrite each other and combine in
// any order and across variants. A function not set is left out of the
// filter. The backdrop filters do the same, with opacity among them.
// Filter, FilterNone, BackdropFilter and BackdropFilterNone still write the
// whole filter. The functions are registered in the utility base, so an
// element never takes its parent's.
var (
	filterFunctions = []Prop{
		blurFilterProp, brightnessFilterProp, contrastFilterProp, grayscaleFilterProp,
		hueRotateFilterProp, invertFilterProp, saturateFilterProp, sepiaFilterProp, dropShadowFilterProp,
	}
	backdropFilterFunctions = []Prop{
		backdropBlurFilterProp, backdropBrightnessFilterProp, backdropContrastFilterProp,
		backdropGrayscaleFilterProp, backdropHueRotateFilterProp, backdropInvertFilterProp,
		backdropOpacityFilterProp, backdropSaturateFilterProp, backdropSepiaFilterProp,
	}
	filters         = composedFilter(filterFunctions)
	backdropFilters = composedFilter(backdropFilterFunctions)
)

// filterFunctionNotSet is what a utility that removes one filter function,
// such as BlurNone, sets it to: its initial value, which is no value, so
// the filter leaves it out and keeps the others.
const filterFunctionNotSet = "initial"

// composedFilter reads each filter function, nothing when not set.
func composedFilter(functions []Prop) string {
	read := make([]string, len(functions))
	for index, function := range functions {
		read[index] = fmt.Sprintf("var(%s,)", function)
	}
	return strings.Join(read, " ")
}

// setFilter sets one of the filter functions, and writes the filter.
func setFilter(function Prop, filter string) ApplyProp {
	return setFilterOf(function, func(*Style) string { return filter })
}

// setFilterOf sets one of the filter functions to what filter writes with
// the style's theme, and writes the filter.
func setFilterOf(function Prop, filter func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(function):   filter(s),
			string(filterProp): filters,
		}
	}
}

// setBackdropFilter sets one of the backdrop filter functions, and writes
// the backdrop filter.
func setBackdropFilter(function Prop, filter string) ApplyProp {
	return setBackdropFilterOf(function, func(*Style) string { return filter })
}

// setBackdropFilterOf sets one of the backdrop filter functions to what
// filter writes with the style's theme, and writes the backdrop filter.
func setBackdropFilterOf(function Prop, filter func(s *Style) string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(function):           filter(s),
			string(backdropFilterProp): backdropFilters,
		}
	}
}
