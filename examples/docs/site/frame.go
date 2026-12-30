package site

// Frame is the layout every page shares; the page fills its slot. Its
// motion blend, sky, teal and mint, colours every backdrop and gradient
// text inside, to match the wash behind the page.
func Frame() IsComponent {
	frame := Div(Slot().Element()).Element().Style(frameStyle...)
	SetPalette(frame, PaletteCyan)
	return Motion(frame).Blend(MotionBlendLagoon)
}

var frameStyle = append([]ApplyProp{MinHScreen(), BgColor(TokenSurface), TextColor(TokenInk), FontSans()}, pageGradient()...)
