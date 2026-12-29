package guide

func init() {
	RegisterSubpage(DocumentationPage{
		Section: Guides,
		Slug:    "htmx/more",
		Title:   "More guides",
		Summary: "The page the htmx guide's Load more button fetches.",
		Content: htmxMore,
	})
}

// htmxMore is a whole page; the htmx guide picks its list out with
// hx-select. The list is styled by the interactive recipe, whose CSS the
// guide's page already has.
func htmxMore() IsComponent {
	return Content(
		Headline("More guides"),
		Paragraph("The htmx guide fetches this page and shows the list below."),
		Ul(
			listItem("Theming: change the tokens every component uses"),
			listItem("Static generation: publish the app as files"),
			listItem("Icons: draw any of the icon sets"),
			listItem("Fonts: load a Google Fonts family and apply it"),
		).Element().Id(htmxMoreId),
	)
}

// listItem is an item of the guide lists.
func listItem(text string) *HtmlElement {
	return interactiveRecipe.Part(Li(Text(text)).Element(), interactiveItem)
}
