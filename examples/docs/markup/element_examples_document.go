package markup

// The examples of the document elements, one per element page. They make
// a page's frame and head, so their pages show the code and the markup
// rather than a preview.

func htmlElement() IsComponent {
	return Html(
		HtmlHead(Title("Harbour Ferries")),
		Body(H1(Text("Harbour Ferries"))),
	).Lang(LangEnglish)
}

func headElement() IsComponent {
	return HtmlHead(
		Meta().CharSet("utf-8"),
		Meta().Name(MetaNameViewport).Content("width=device-width, initial-scale=1"),
		Title("Harbour Ferries"),
		HtmlLink().Rel(RelStylesheet).Href("/styles.css"),
	)
}

func bodyElement() IsComponent {
	return Body(Main(H1(Text("Timetable")), P(Text("The first ferry leaves at 06:20."))))
}

func titleElement() IsComponent { return Title("Timetable | Harbour Ferries") }

func metaElement() IsComponent {
	return HtmlHead(
		Meta().CharSet("utf-8"),
		Meta().Name(MetaNameDescription).Content("Ferry times between Portsmouth and Ryde."),
		Meta().Name(MetaNameThemeColor).Content("#0e7490"),
	)
}

func linkElement() IsComponent {
	return HtmlHead(
		HtmlLink().Rel(RelStylesheet).Href("/styles.css"),
		HtmlLink().Rel(RelPreload).Href("/fonts/inter.woff2").As(AsFont).Type("font/woff2").CrossOrigin(CrossOriginAnonymous),
		HtmlLink().Rel(RelIcon).Href("/favicon.svg").Type("image/svg+xml"),
	)
}

func styleElement() IsComponent {
	return HtmlHead(HtmlStyle("body { margin: 0 }").Media("screen"))
}

func scriptElement() IsComponent {
	return HtmlHead(
		Script().Src("/scripts/timetable.js").Type("module").Defer(),
		Script().Src("/scripts/legacy.js").NoModule(),
	)
}

func noScriptElement() IsComponent {
	return NoScript(P(Text("The live departures board needs JavaScript.")))
}

func baseElement() IsComponent {
	return HtmlHead(Base().Href("https://example.com/ferries/").Target(TargetSelf))
}

func fragmentElement() IsComponent {
	return HtmlFragment(H2(Text("Timetable")), P(Text("A fragment adds its children without an element of its own.")))
}
