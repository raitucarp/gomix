package utility

func utilityCard() IsComponent {
	return Div(
		H3(Text("Utility styles")).Element().Style(TextLg(), FontSemibold()),
		P(Text("Each style function becomes one CSS declaration.")).Element().Style(TextSm(), TextColor(TokenInkSoft)),
	).Element().Style(
		Px(6), Py(4), RoundedLg(),
		BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge),
		Hover(BorderColor(TokenEdgeStrong)),
	)
}

func sharedStyle() IsComponent {
	chip := []ApplyProp{Px(3), Py(1), RoundedFull(), TextSm(), BgColor(TokenSurfaceTint)}
	return Div(
		Span(Text("Ferries")).Element().Style(chip...),
		Span(Text("Timetables")).Element().Style(chip...),
		Span(Text("Fares")).Element().Style(append(chip, FontSemibold())...),
	).Element().Style(CssFlex(), Gap(2))
}

func spacingScale() IsComponent {
	bar := func(label string, width ApplyProp) IsElement {
		return Div(
			HtmlCode(Text(label)).Element().Style(W(40), TextSm()),
			Div().Element().Style(width, H(3), RoundedSm(), BgColor(TokenPaletteFill)),
		).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
	}
	return Div(
		bar("W(4)", W(4)),
		bar("W(16)", W(16)),
		bar("W(32)", W(32)),
		bar("WBy(Rem(10))", WBy(Rem(10))),
		bar("WFraction(0.25)", WFraction(0.25)),
	).Element().Style(CssFlex(), FlexCol(), Gap(2))
}
