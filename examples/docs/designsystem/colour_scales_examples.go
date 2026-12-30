package designsystem

func scaleSwatches() IsComponent {
	keys := []int{25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}
	var rows []IsElement
	for _, scale := range []string{"tide", "tide-dark", "sand", "sand-dark"} {
		var swatches []IsElement
		for _, key := range keys {
			swatches = append(swatches, Div().Element().Style(BgColor(DesignScaleColor(scale, key)), H(10), RoundedMd()))
		}
		rows = append(rows,
			Div(Text(scale)).Element().Style(TextSm(), FontMedium()),
			Div(swatches...).Element().Style(CssGrid(), GridCols(12), Gap(1)),
		)
	}
	return Harbour.Apply(Div(rows...).Element().Style(CssFlex(), FlexCol(), Gap(2)))
}

func scalePalettes() IsComponent {
	return Harbour.Apply(framed(
		Div(
			Button(Text("Book a crossing")).Palette("tide"),
			Button(Text("Book a crossing")).Palette("sand"),
			Button(Text("Timetable")).Palette("tide").VariantSubtle(),
			Button(Text("Timetable")).Palette("sand").VariantSubtle(),
		).Element().Style(CssFlex(), FlexWrap(), Gap(3)),
		Div(
			Badge(Text("On time")).Palette("tide"),
			Badge(Text("Delayed")).Palette("sand"),
			Badge(Text("On time")).Palette("tide").VariantSolid(),
			Badge(Text("Delayed")).Palette("sand").VariantSolid(),
		).Element().Style(CssFlex(), FlexWrap(), Gap(3)),
	))
}

func scaleUtilities() IsComponent {
	return Harbour.Apply(Div(
		Text("Next sailing 07:40"),
	).Element().Style(
		BgColor(DesignScaleColor("tide", 100)),
		TextColor(DesignScaleColor("tide", 950)),
		BorderL(ValuePx(4)), BorderColor(DesignScaleColor("tide", 700)),
		Px(4), Py(3), RoundedMd(),
	))
}
