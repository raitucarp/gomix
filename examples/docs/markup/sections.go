package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   2,
		Slug:    "sections",
		Title:   "Sections and headings",
		Summary: "Header, Nav, Main, Article, Section, Aside, Footer and the headings that give a page its outline.",
		Content: sectionsPage,
	})
}

func sectionsPage() IsComponent {
	return Content(
		Headline("Sections and headings"),
		Lead("The sectioning elements give a page an outline that readers and assistive technology use to find their way around it."),
		Paragraph("The sectioning elements give a page its outline, which assistive technology uses to move around it: Header, Nav, Main, Article, Section, Aside, Footer and Search, with Address for contact details. H1 to H6 are headings; HGroup keeps a heading with its subtitle."),
		Example("An article's outline", articleOutline),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
