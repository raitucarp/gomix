package addon

func init() {
	RegisterSubpage(DocumentationPage{
		Section: Addons,
		Slug:    "htmx/greeting",
		Title:   "A greeting for htmx",
		Summary: "The page the htmx examples fetch.",
		Content: htmxGreetingPage,
	})
}

// htmxGreetingPage is a whole page; the htmx examples pick parts out of
// it with Select. The parts are styled by the demo recipe, whose CSS is
// already on the page that shows them.
func htmxGreetingPage() IsComponent {
	greeting := Div(
		demoRecipe.Part(Span(Text("Hello from another page.")).Element(), demoMarker),
		P(Text("htmx fetched this page and picked out this element by its id.")),
	).Element().Id(htmxGreetingId)
	item := demoRecipe.Part(Li(Text("An item from the greeting page")).Element(), demoValue)
	item.AddAttributeBool(htmxItemAttribute)
	return Content(
		Headline("A greeting for htmx"),
		Paragraph("The htmx page fetches this page and shows the parts below."),
		greeting,
		Ul(item),
	)
}
