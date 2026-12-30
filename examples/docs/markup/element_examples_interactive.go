package markup

// The examples of the interactive elements, one per element page.

func detailsElement() IsComponent {
	return Details(
		Summary(Text("Can I take a bicycle?")),
		P(Text("Yes, bicycles travel free on every crossing.")),
	).Open()
}

func summaryElement() IsComponent {
	return Details(Summary(Text("Are dogs allowed?")), P(Text("Dogs on a lead are welcome on the open deck.")))
}

func dialogElement() IsComponent {
	return Div(
		HtmlButton(Text("Show the notice")).Command(CommandShowModal).CommandFor("ferry-notice"),
		HtmlDialog(P(Text("The 07:40 sailing is cancelled."))).ClosedBy(ClosedByAny).Element().Id("ferry-notice").Children(
			HtmlButton(Text("Close")).Command(CommandClose).CommandFor("ferry-notice"),
		),
	)
}

func templateElement() IsComponent {
	return Div(
		Template(Li(Text("A sailing, cloned by a script"))).Element().Id("sailing-row"),
		P(Text("A template's content is not shown until a script uses it.")),
	)
}
