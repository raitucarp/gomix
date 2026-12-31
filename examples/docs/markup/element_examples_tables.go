package markup

// The examples of the table elements, one per element page.

// sailingsTable is the table most table examples show.
func sailingsTable() *HtmlElement {
	return HtmlTable(
		Caption(Text("Morning sailings")),
		THead(Tr(Th(Text("Departs")).Scope(ScopeCol), Th(Text("Arrives")).Scope(ScopeCol))),
		TBody(
			Tr(Td(Text("06:20")), Td(Text("07:00"))),
			Tr(Td(Text("07:40")), Td(Text("08:20"))),
		),
		TFoot(Tr(Td(Text("Every forty minutes until 22:00")).ColSpan(2))),
	).Element()
}

func tableElement() IsComponent { return sailingsTable() }

func captionElement() IsComponent { return sailingsTable() }

func theadElement() IsComponent { return sailingsTable() }

func tbodyElement() IsComponent { return sailingsTable() }

func tfootElement() IsComponent { return sailingsTable() }

func trElement() IsComponent {
	return HtmlTable(TBody(Tr(Th(Text("Monday")).Scope(ScopeRow), Td(Text("12 sailings")))))
}

func thElement() IsComponent {
	return HtmlTable(
		Tr(Th(Text("Return fare")).Abbr("Return").Scope(ScopeCol).Element().Id("return-fare")),
		Tr(Td(Text("£18")).Headers("return-fare")),
	)
}

func tdElement() IsComponent {
	return HtmlTable(
		Tr(Th(Text("Day")).Element().Id("day"), Th(Text("Sailings")).Element().Id("sailings")),
		Tr(Td(Text("Weekdays")).Headers("day"), Td(Text("12")).Headers("sailings")),
		Tr(Td(Text("Closed on 25 December")).ColSpan(2)),
	)
}

func colGroupElement() IsComponent {
	return HtmlTable(
		ColGroup(Col().Span(1)).Span(2),
		Tr(Td(Text("06:20")), Td(Text("07:00"))),
	)
}

func colElement() IsComponent {
	return HtmlTable(
		ColGroup(Col().Span(2).Element().Style(BgColor(TokenSurfaceCard))),
		Tr(Td(Text("06:20")), Td(Text("07:00"))),
	)
}
