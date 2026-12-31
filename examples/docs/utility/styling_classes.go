package utility

func sharedClassNames() IsComponent {
	tag := []ApplyProp{Px(3), Py(1), RoundedMd(), BgColor(TokenSurfaceTint)}
	first := Span(Text("First")).Element().Style(tag...)
	second := Span(Text("Second, with longer text")).Element().Style(tag...)
	third := Span(Text("Third")).Element().Style(append(tag, FontBold())...)
	return Div(
		Div(first, second, third).Element().Style(CssFlex(), FlexWrap(), Gap(2), Mb(4)),
		DataTable(
			[]string{"Element", "Its class"},
			[]string{"First", first.ClassName()},
			[]string{"Second, with longer text", second.ClassName()},
			[]string{"Third, also bold", third.ClassName()},
		),
	)
}

func utilityOverRecipe() IsComponent {
	return Div(
		Badge(Text("The recipe alone")),
		Badge(Text("Recipe and utilities")).Element().Style(RoundedFull(), Px(3), Uppercase(), TrackingWide()),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3))
}

func containerQuery() IsComponent {
	panel := func(width ApplyProp) IsElement {
		item := func(label string) IsElement {
			return Div(Text(label)).Element().Style(Px(3), Py(2), RoundedMd(), BgColor(TokenSurfaceTint))
		}
		return Div(
			Div(item("Departures"), item("Arrivals")).Element().Style(CssGrid(), Gap(2), ContainerSm(GridCols(2))),
		).Element().Style(
			width, CSSProperty("container-type", "inline-size"),
			Px(3), Py(3), Border(), BorderColor(TokenEdge), RoundedMd(),
		)
	}
	return Div(panel(W(56)), panel(WFull())).Element().Style(CssFlex(), FlexCol(), Gap(3))
}
