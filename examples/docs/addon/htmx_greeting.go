package addon

func init() {
	RegisterSubpage(DocumentationPage{
		Section: Addons,
		Slug:    "htmx/greeting",
		Title:   "A greeting for htmx",
		Summary: "The page the htmx example fetches.",
		Content: htmxGreetingPage,
	})
}

// htmxGreetingPage is a whole page; the htmx example picks the greeting
// out of it with hx-select. The greeting is styled by the demo recipe,
// whose CSS is already on the page that shows it.
func htmxGreetingPage() IsComponent {
	greeting := Div(
		demoRecipe.Part(Span(Text("Hello from another page.")).Element(), demoMarker),
		P(Text("htmx fetched this page and picked out this element by its id.")),
	).Element().Id(htmxGreetingId)
	return Content(
		Headline("A greeting for htmx"),
		Paragraph("The htmx page fetches this page and shows the part below."),
		greeting,
	)
}
