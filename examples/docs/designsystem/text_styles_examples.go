package designsystem

func textStyles() IsComponent {
	return Harbour.Apply(framed(
		Div(Text("Summer timetable")).Element().Style(DesignTypography("eyebrow"), Uppercase(), TextColor(DesignScaleColor("tide", 700))),
		H2(Text("Out to the lighthouse and back")).Element().Style(DesignTypography("display"), M(0)),
		P(Text("Crossings leave the harbour wall every forty minutes, and the last boat back waits for the evening train.")).Element().Style(M(0), TextColor(TokenInkSoft)),
	))
}

func textRadii() IsComponent {
	return Div(
		Div(Text("gomix")).Element().Style(BgColor(TokenSurfaceTint), RoundedXl(), CssP(6), TextCenter()),
		Harbour.Apply(Div(Text("Harbour")).Element().Style(BgColor(TokenSurfaceTint), RoundedXl(), CssP(6), TextCenter())),
	).Element().Style(CssGrid(), GridCols(2), Gap(4))
}
