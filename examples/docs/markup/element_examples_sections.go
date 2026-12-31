package markup

// The examples of the sections and headings elements, one per element
// page.

func headerElement() IsComponent {
	return Header(
		H1(Text("Harbour Ferries")),
		P(Text("Crossings every forty minutes, all year round.")),
	)
}

func navElement() IsComponent {
	return Nav(
		Ul(
			Li(A(Text("Timetable")).Href("/timetable")),
			Li(A(Text("Fares")).Href("/fares")),
			Li(A(Text("Contact")).Href("/contact")),
		),
	).Element().Aria("label", "Main")
}

func mainElement() IsComponent {
	return Main(
		H1(Text("Timetable")),
		P(Text("The first ferry leaves at 06:20.")),
	)
}

func articleElement() IsComponent {
	return Article(
		H2(Text("New winter timetable")),
		P(Text("From December, the last crossing leaves at 22:00.")),
		Footer(Small(Text("Posted on 30 December"))),
	)
}

func sectionElement() IsComponent {
	return Section(
		H2(Text("Fares")),
		P(Text("Children under five travel free.")),
	).Element().Aria("labelledby", "fares")
}

func asideElement() IsComponent {
	return Aside(
		H3(Text("Good to know")),
		P(Text("Bicycles travel free on every crossing.")),
	)
}

func footerElement() IsComponent {
	return Footer(
		P(Text("Harbour Ferries, Pier 3")),
		Small(Text("Prices include tax.")),
	)
}

func searchElement() IsComponent {
	return Search(
		Form(
			Label(Text("Find a sailing")).For("sailing-search"),
			HtmlInput().Type(SearchInputType).Name("q").Element().Id("sailing-search"),
			HtmlButton(Text("Search")),
		),
	)
}

func addressElement() IsComponent {
	return Address(
		Text("Harbour office, Pier 3"), Br(),
		A(Text("office@example.com")).Href("mailto:office@example.com"),
	)
}

func h1Element() IsComponent { return H1(Text("Harbour Ferries")) }

func h2Element() IsComponent { return H2(Text("Timetable")) }

func h3Element() IsComponent { return H3(Text("Weekdays")) }

func h4Element() IsComponent { return H4(Text("Morning sailings")) }

func h5Element() IsComponent { return H5(Text("Before 08:00")) }

func h6Element() IsComponent { return H6(Text("Footnotes")) }

func hgroupElement() IsComponent {
	return HGroup(
		H2(Text("Harbour Ferries")),
		P(Text("Since 1924")),
	)
}
