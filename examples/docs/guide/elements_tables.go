package guide

func dataTable() IsComponent {
	cell := []ApplyProp{Px(3), Py(2), BorderB(), BorderColor(TokenBorder), TextLeft()}
	crossing := func(from string, to string, departs string, minutes string) IsElement {
		return Tr(
			Th(Text(from)).Scope(ScopeRow).Element().Style(cell...),
			Td(Text(to)).Element().Style(cell...),
			Td(Text(departs)).Element().Style(cell...),
			Td(Text(minutes)).Element().Style(append(cell, TextRight(), TabularNums())...),
		)
	}

	return HtmlTable(
		Caption(Text("Weekday crossings")).Element().Style(CaptionBottom(), Pt(2), TextSm(), TextColor(TokenFgMuted)),
		THead(Tr(
			Th(Text("From")).Scope(ScopeCol).Element().Style(cell...),
			Th(Text("To")).Scope(ScopeCol).Element().Style(cell...),
			Th(Text("Departs")).Scope(ScopeCol).Element().Style(cell...),
			Th(Text("Minutes")).Scope(ScopeCol).Element().Style(append(cell, TextRight())...),
		)),
		TBody(
			crossing("Harbour", "North Island", "06:30", "45"),
			crossing("North Island", "South Island", "08:00", "30"),
			crossing("South Island", "Harbour", "09:15", "55"),
		),
		TFoot(Tr(
			Th(Text("Total")).Scope(ScopeRow).Element().Style(cell...),
			Td().Element().Style(cell...),
			Td().Element().Style(cell...),
			Td(Text("130")).Element().Style(append(cell, TextRight(), FontSemibold())...),
		)),
	).Element().Style(WFull(), BorderCollapse(), TextSm())
}
