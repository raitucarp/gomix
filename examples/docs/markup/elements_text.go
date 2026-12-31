package markup

import "time"

// noonOnTheFourth is the time the text examples mark up.
var noonOnTheFourth = time.Date(2027, time.January, 4, 12, 0, 0, 0, time.UTC)

func articleOutline() IsComponent {
	return Article(
		Header(
			HGroup(
				H2(Text("Winter timetable")),
				P(Text("Ferries between the islands, November to March")),
			),
			Nav(A(Text("Weekdays")).Href("#weekdays"), Text(" · "), A(Text("Weekends")).Href("#weekends")),
		),
		Section(
			H3(Text("Weekdays")).Element().Id("weekdays"),
			P(Text("Four crossings a day, the first at 06:30.")),
		),
		Aside(P(Text("Crossings are cancelled in winds above force 8."))),
		Footer(Address(Text("Harbour office, Quay Street 1"))),
	)
}

func phrasingElements() IsComponent {
	return P(
		Strong(Text("Boarding closes at 06:15.")),
		Text(" Arrive "), HtmlEm(Text("before")), Text(" the barrier comes down. Press "),
		HtmlKbd(Text("Ctrl")), Text(" + "), HtmlKbd(Text("P")),
		Text(" to print your ticket, or run "), HtmlCode(Text("gomix generate")), Text(" to rebuild it. The "),
		Abbr(Text("ETA")).Element().Title("estimated time of arrival"),
		Text(" is "), Time(Text("noon on the 4th")).DateTime(noonOnTheFourth), Text(", for container "),
		Data(Text("forty-foot unit 21")).Value("TGU-4021"), Text(". "),
		HtmlMark(Text("Bring a photo ID.")), Text(" "),
		Small(Text("Fares include tax.")),
	)
}

func editsAndQuotes() IsComponent {
	return Div(
		P(
			Text("The ferry sails on "), Del(Text("Tuesday")).DateTime(noonOnTheFourth),
			Text(" "), Ins(Text("Wednesday")).DateTime(noonOnTheFourth), Text("."),
		),
		P(
			Text("The captain called it "), Q(Text("the calmest crossing of the year")),
			Text(", as reported in "), Cite(Text("Harbour Weekly")), Text("."),
		),
		P(Text("A ship's "), Dfn(Text("draught")), Text(" is the depth of water it needs to float.")),
		P(
			Text("Water is H"), Sub(Text("2")), Text("O; the bay holds about 10"), Sup(Text("9")), Text(" litres of it. "),
			Text("The port of "), Ruby(Text("横浜"), Rp(Text("(")), Rt(Text("Yokohama")), Rp(Text(")"))),
			Text(" welcomed the "), Bdi(Text("نسيم البحر")), Text(" today."),
		),
	).Element().Style(CssFlex(), FlexCol(), Gap(2))
}

func lists() IsComponent {
	return Div(
		Ul(Li(Text("Life jackets")), Li(Text("Flares")), Li(Text("A radio"))).Element().Style(ListDisc(), Pl(5)),
		Ol(Li(Text("Cast off")), Li(Text("Clear the harbour")), Li(Text("Set course"))).Start(1).Element().Style(ListDecimal(), Pl(5)),
		Dl(
			Dt(Text("Draught")), Dd(Text("The depth of water a ship needs.")),
			Dt(Text("Beam")), Dd(Text("A ship's width at its widest point.")),
		),
	).Element().Style(CssGrid(), Gap(6), Md(GridCols(3)))
}

func groupingElements() IsComponent {
	return Div(
		Figure(
			HtmlBlockquote(P(Text("A calm sea never made a skilled sailor."))),
			FigCaption(Text("A sailors' proverb")),
		),
		Hr(),
		Pre(Text("Tide   Time    Height\nHigh   04:12   1.8 m\nLow    10:31   0.4 m\nHigh   16:40   1.9 m")),
	).Element().Style(CssFlex(), FlexCol(), Gap(4))
}
