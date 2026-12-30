package utility

func themeSteps() IsComponent {
	sample := func(label string, step ...ApplyProp) IsElement {
		look := []ApplyProp{Px(4), Py(3), TextXs(), BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge)}
		return Div(HtmlCode(Text(label))).Element().Style(append(look, step...)...)
	}
	return Div(
		sample("RoundedSm()", RoundedSm()),
		sample("RoundedXl()", RoundedXl()),
		sample("RoundedFull()", RoundedFull()),
		sample("ShadowSm()", RoundedMd(), ShadowSm()),
		sample("ShadowLg()", RoundedMd(), ShadowLg()),
		sample("TextLg()", RoundedMd(), TextLg()),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(4))
}

func paletteTokens() IsComponent {
	notice := func(palette Palette, message string) IsElement {
		box := Div(Text(message)).Element().Style(
			Px(4), Py(3), RoundedMd(),
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk),
			BorderS(ValuePx(4)), BorderColor(TokenPaletteFill),
		)
		SetPalette(box, palette)
		return box
	}
	return Div(
		notice(PaletteBlue, "The 06:30 ferry is on time."),
		notice(PaletteGreen, "Your ticket is booked."),
		notice(PaletteOrange, "Expect delays in high winds."),
	).Element().Style(CssGrid(), Gap(2))
}
