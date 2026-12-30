package designsystem

func roleCard() IsComponent {
	return Harbour.Apply(framed(ferryCard()))
}

func defaultPalette() IsComponent {
	return Div(
		framed(Div(Button(Text("Book")), Button(Text("Timetable")).VariantOutline()).Element().Style(CssFlex(), Gap(3))),
		Harbour.Apply(framed(Div(Button(Text("Book")), Button(Text("Timetable")).VariantOutline()).Element().Style(CssFlex(), Gap(3)))),
	).Element().Style(CssGrid(), GridCols(2), Gap(4))
}

func modes() IsComponent {
	sailing := func(mode string) *HtmlElement {
		card := framed(
			Div(Text(mode)).Element().Style(DesignTypography("eyebrow"), Uppercase()),
			Card(
				CardHeader(CardTitle(Text("07:40 to Lighthouse Point"))),
				CardFooter(Button(Text("Book")), Button(Text("Times")).VariantOutline()),
			).VariantOutline(),
		)
		if mode == "no mode" {
			return card
		}
		return DesignSetMode(card, mode)
	}
	return Harbour.Apply(Div(
		sailing("no mode"),
		sailing("compact"),
		sailing("contrast"),
	).Element().Style(CssGrid(), GridCols(1), Lg(GridCols(3)), Gap(4)))
}
