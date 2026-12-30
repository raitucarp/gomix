package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   4,
		Slug:    "lists",
		Title:   "Lists and grouping",
		Summary: "Ordered, unordered and description lists, figures, quotations and preformatted text.",
		Content: listsPage,
	})
}

func listsPage() IsComponent {
	return Content(
		Headline("Lists and grouping"),
		Lead("Lists, figures and blocks of quoted or preformatted text group content inside a section."),
		Paragraph("Ul and Ol are lists, with Li items; Ol's Start and Reversed number them. Dl is a description list of terms (Dt) and details (Dd). Figure groups an image, a quotation or a code listing with its FigCaption. Pre keeps whitespace, Blockquote quotes a passage and Hr separates topics."),
		Example("Lists", lists),
		Example("Figures, quotations and preformatted text", groupingElements),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
