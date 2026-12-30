package site

// Frame is the layout every page shares; the page fills its slot.
func Frame() IsComponent {
	frame := Div(Slot().Element()).Element().Style(frameStyle...)
	SetPalette(frame, PaletteCyan)
	return frame
}

var frameStyle = append([]ApplyProp{MinHScreen(), BgColor(TokenSurface), TextColor(TokenInk), FontSans()}, pageGradient()...)
