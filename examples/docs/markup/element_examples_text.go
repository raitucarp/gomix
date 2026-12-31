package markup

// The examples of the text elements, one per element page.

func divElement() IsComponent {
	return Div(
		P(Text("A div groups content when no other element says what it is.")),
	).Element().Style(Px(4), Py(3), Border(), BorderColor(TokenEdge), RoundedMd())
}

func pElement() IsComponent {
	return P(Text("The ferry leaves from Pier 3. Arrive ten minutes early."))
}

func spanElement() IsComponent {
	return P(Text("Next sailing: "), Span(Text("06:20")).Element().Style(FontSemibold()))
}

func aElement() IsComponent {
	return P(
		A(Text("Download the timetable")).Href("/timetable.pdf").Download("timetable.pdf"),
		Text(" or "),
		A(Text("open the map")).Href("https://example.com/map").Target(TargetBlank).Rel(Noopener),
	)
}

func strongElement() IsComponent {
	return P(Strong(Text("Boarding closes at 06:15.")), Text(" Late arrivals cannot board."))
}

func emElement() IsComponent {
	return P(Text("Arrive "), HtmlEm(Text("before")), Text(" the barrier comes down."))
}

func bElement() IsComponent {
	return P(Text("Pack "), B(Text("warm clothes")), Text(" and a raincoat."))
}

func iElement() IsComponent {
	return P(Text("The ship "), I(Text("Morning Star")), Text(" sails at noon."))
}

func uElement() IsComponent {
	return P(Text("A common misspelling: "), U(Text("ferrys")), Text("."))
}

func sElement() IsComponent {
	return P(S(Text("£12")), Text(" £9 until Friday."))
}

func smallElement() IsComponent {
	return P(Text("Return ticket £18 "), Small(Text("(tax included)")))
}

func markElement() IsComponent {
	return P(Text("Please "), HtmlMark(Text("bring a photo ID")), Text(" to board."))
}

func codeElement() IsComponent {
	return P(Text("Rebuild the site with "), HtmlCode(Text("gomix generate")), Text("."))
}

func kbdElement() IsComponent {
	return P(Text("Press "), HtmlKbd(Text("Ctrl")), Text(" + "), HtmlKbd(Text("P")), Text(" to print your ticket."))
}

func sampElement() IsComponent {
	return P(Text("The machine replied "), Samp(Text("Ticket printed")), Text("."))
}

func varElement() IsComponent {
	return P(Text("A crossing takes "), Var(Text("d")), Text(" ÷ "), Var(Text("v")), Text(" hours."))
}

func abbrElement() IsComponent {
	return P(Text("Our "), Abbr(Text("ETA")).Element().Title("estimated time of arrival"), Text(" is noon."))
}

func dfnElement() IsComponent {
	return P(Text("A ship's "), Dfn(Text("draught")), Text(" is the depth of water it needs to float."))
}

func citeElement() IsComponent {
	return P(Text("As reported in "), Cite(Text("Harbour Weekly")), Text("."))
}

func qElement() IsComponent {
	return P(Text("The captain called it "), Q(Text("the calmest crossing of the year")).Cite("https://example.com/report"), Text("."))
}

func timeElement() IsComponent {
	return P(Text("The winter timetable starts at "), Time(Text("noon on the 4th")).DateTime(noonOnTheFourth), Text("."))
}

func dataElement() IsComponent {
	return P(Text("Container "), Data(Text("forty-foot unit 21")).Value("TGU-4021"), Text(" is on board."))
}

func subElement() IsComponent {
	return P(Text("Sea water is mostly H"), Sub(Text("2")), Text("O."))
}

func supElement() IsComponent {
	return P(Text("The 1"), Sup(Text("st")), Text(" sailing leaves at 06:20."))
}

func insElement() IsComponent {
	return P(Text("The ferry sails on "), Ins(Text("Wednesday")).DateTime(noonOnTheFourth).Cite("/notices/12"), Text("."))
}

func delElement() IsComponent {
	return P(Text("The ferry sails on "), Del(Text("Tuesday")).DateTime(noonOnTheFourth).Cite("/notices/12"), Text("."))
}

func bdiElement() IsComponent {
	return Ul(
		Li(Bdi(Text("إيان")), Text(": 3 tickets")),
		Li(Bdi(Text("Maria")), Text(": 2 tickets")),
	)
}

func bdoElement() IsComponent {
	return P(Bdo().Rtl().Element().Children(Text("This text runs right to left.")))
}

func rubyElement() IsComponent {
	return P(Ruby(Text("港"), Rp(Text("(")), Rt(Text("みなと")), Rp(Text(")"))))
}

func rtElement() IsComponent {
	return P(Ruby(Text("船"), Rt(Text("ふね"))))
}

func rpElement() IsComponent {
	return P(Ruby(Text("海"), Rp(Text("(")), Rt(Text("うみ")), Rp(Text(")"))))
}

func brElement() IsComponent {
	return Address(Text("Harbour office"), Br(), Text("Pier 3"), Br(), Text("Portsmouth"))
}

func wbrElement() IsComponent {
	return P(Text("harbour"), Wbr(), Text("ferries"), Wbr(), Text("timetable"), Wbr(), Text("winter"), Wbr(), Text("edition.pdf"))
}

func textElement() IsComponent {
	return P(Text("Text writes plain words, escaped: <b> stays as written."))
}
