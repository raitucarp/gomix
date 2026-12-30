package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   10,
		Slug:    "document",
		Title:   "The document and its head",
		Summary: "Html, Head, Body and the head elements, for the rare page that needs them.",
		Content: documentPage,
	})
}

func documentPage() IsComponent {
	return Content(
		Headline("The document and its head"),
		Lead("The document's own elements, Html, Head and Body, are written by the app; the head elements are there for the rare page that needs one more."),
		Paragraph("An app rarely builds Html, Head or Body itself: Web and PageAt write the document, its title, the theme and the CSS. The head elements (Title, Meta, HtmlLink, Script, HtmlStyle, Base) exist for the few pages that need one more, such as a script that only one page loads. Put it in the page's content, as the htmx and Google Fonts addon pages do."),
		CodeListing(elementsHeadSnippet),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
