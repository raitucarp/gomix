package styles

// forcedColorAdjustProp is the forced-color-adjust property: whether the
// browser may replace an element's colours in a forced colours mode, such
// as Windows High Contrast.
const forcedColorAdjustProp Prop = "forced-color-adjust"

// ForcedColorAdjustAuto lets the browser replace the element's colours in a
// forced colours mode, the default.
func ForcedColorAdjustAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(forcedColorAdjustProp): "auto"}
	}
}

// ForcedColorAdjustNone keeps the element's own colours in a forced colours
// mode, for content whose colours carry meaning, such as a colour picker.
func ForcedColorAdjustNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(forcedColorAdjustProp): "none"}
	}
}
