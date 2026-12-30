package markup

// The examples of the list and grouping elements, one per element page.

func ulElement() IsComponent {
	return Ul(Li(Text("Pack a coat")), Li(Text("Bring a photo ID")), Li(Text("Arrive early")))
}

func olElement() IsComponent {
	return Ol(
		Li(Text("Buy a ticket")), Li(Text("Show it at the barrier")), Li(Text("Board the ferry")),
	).Start(1).Type(OrderedListUpperRoman)
}

func liElement() IsComponent {
	return Ol(Li(Text("Portsmouth")).Value(3), Li(Text("Ryde")), Li(Text("Cowes")))
}

func menuElement() IsComponent {
	return HtmlMenu(Li(HtmlButton(Text("Copy link"))))
}

func dlElement() IsComponent {
	return Dl(
		Dt(Text("Departs")), Dd(Text("06:20")),
		Dt(Text("Arrives")), Dd(Text("07:00")),
	)
}

func dtElement() IsComponent {
	return Dl(Dt(Text("Draught")), Dd(Text("The depth of water a ship needs.")))
}

func ddElement() IsComponent {
	return Dl(Dt(Text("Crossing")), Dd(Text("Forty minutes, weather allowing.")))
}

func figureElement() IsComponent {
	return Figure(
		Img().Src(harbourDayImage).Alt("The harbour by day").Width(240).Height(135),
		FigCaption(Text("The harbour wall at low tide.")),
	)
}

func figCaptionElement() IsComponent {
	return Figure(
		HtmlBlockquote(P(Text("The crossing takes forty minutes."))),
		FigCaption(Text("Harbour Ferries timetable")),
	)
}

func blockquoteElement() IsComponent {
	return HtmlBlockquote(P(Text("The calmest crossing of the year."))).Cite("https://example.com/report")
}

func preElement() IsComponent {
	return Pre(Text("06:20  Portsmouth\n07:00  Ryde\n07:40  Portsmouth"))
}

func hrElement() IsComponent {
	return Div(P(Text("Weekday sailings.")), Hr(), P(Text("Weekend sailings.")))
}
