package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   3,
		Slug:    "phrasing",
		Title:   "Text",
		Summary: "Phrasing elements for the words inside a paragraph: emphasis, code, quotations, edits and more.",
		Content: textPage,
	})
}

func textPage() IsComponent {
	return Content(
		Headline("Text"),
		Lead("Phrasing elements mark up words inside a paragraph, and each one says what the words are, not only how they look."),
		Paragraph("Phrasing elements mark up words within a paragraph. Each carries meaning, not only a look: Strong is importance, Em is stress, Mark is relevance, Code and Kbd are code and keys, Abbr expands an abbreviation, Time and Data carry a value a machine can read."),
		Example("Phrasing elements", phrasingElements),
		Example("Edits, quotations and annotations", editsAndQuotes),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
