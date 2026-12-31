package site

// pageGradient is the faint wash of colour behind every page: sky from the
// top left, teal from the top right and mint from the bottom. The cool,
// sea-like blues and greens set off the mascot's warm tan instead of
// blending with it. Each is a
// translucent step of its scale, with its own value for dark mode, so the
// wash is as soft on a dark page as on a light one. It stays in place while
// the page scrolls.
func pageGradient() []ApplyProp {
	return []ApplyProp{
		Bg(Layers(
			glow("sky", Percent(0), Percent(0)),
			glow("teal", Percent(100), Percent(0)),
			glow("mint", Percent(50), Percent(100)),
		)),
		BgFixed(),
		BgNoRepeat(),
	}
}

// glow is a translucent ellipse of a colour scale fading out from a point
// of the viewport.
func glow(scale string, x Value, y Value) Value {
	colour := LightDarkColor(
		DesignScaleColor(scale+"-alpha", glowStep),
		DesignScaleColor(scale+"-dark-alpha", glowStep),
	)
	return RadialGradient(ColorStop(colour, Percent(0)), ColorStop(Transparent(), Percent(100))).
		Size(Percent(70), Percent(60)).
		At(x, y)
}

// glowStep is the step of each scale the wash is painted with: light
// enough to sit under text without lowering its contrast.
const glowStep = 100
