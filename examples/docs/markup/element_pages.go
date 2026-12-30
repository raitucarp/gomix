package markup

// elementPages links to the page of each kind of element.
func elementPages() *HtmlElement {
	return RelatedLinks(
		RelatedLink{Title: "Sections and headings: the outline of a page", Path: "/elements/sections"},
		RelatedLink{Title: "Text: emphasis, code, quotations and edits", Path: "/elements/phrasing"},
		RelatedLink{Title: "Lists and grouping: lists, figures and preformatted text", Path: "/elements/lists"},
		RelatedLink{Title: "Forms: inputs, labels, choices and ranges", Path: "/elements/forms"},
		RelatedLink{Title: "Interactive elements: disclosures and popovers", Path: "/elements/interactive"},
		RelatedLink{Title: "Media: images, video, audio and embedded pages", Path: "/elements/media"},
		RelatedLink{Title: "Tables: data in rows and columns", Path: "/elements/tables"},
		RelatedLink{Title: "SVG: drawings from embedded files", Path: "/elements/vector-graphics"},
		RelatedLink{Title: "The document and its head", Path: "/elements/document"},
		RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
	)
}
