package styles

// ForcedColorAdjustAuto lets the browser replace the element's colours with
// the system's in forced-colours mode, as it does by default.
func ForcedColorAdjustAuto() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(forcedColorAdjustProp): "auto",
		}
	}
}

// ForcedColorAdjustNone keeps the element's own colours in forced-colours
// mode, for what would lose its meaning otherwise, such as a colour swatch
// or the filled part of a progress bar drawn in system colours.
func ForcedColorAdjustNone() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(forcedColorAdjustProp): "none",
		}
	}
}

// ForcedColorAdjustPreserveParentColor keeps the colour the element
// inherits in forced-colours mode, so an SVG icon drawn in currentColor
// matches the text around it.
func ForcedColorAdjustPreserveParentColor() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(forcedColorAdjustProp): "preserve-parent-color",
		}
	}
}
