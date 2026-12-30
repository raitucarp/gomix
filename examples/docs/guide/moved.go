package guide

func init() {
	RegisterSubpage(DocumentationPage{
		Section: Guides,
		Slug:    "elements",
		Title:   "Elements has moved",
		Content: func() IsComponent {
			return movedPage("Elements", "The elements guide is now a section of its own, with a page for each kind of element.", "/elements/")
		},
	})
	RegisterSubpage(DocumentationPage{
		Section: Guides,
		Slug:    "styling",
		Title:   "Utility classes have moved",
		Content: func() IsComponent {
			return movedPage("Styles", "The utility classes guide is now the Styles section, with a page for each group of utilities and the CSS each one writes.", "/styles/")
		},
	})
}

// movedPage stands at the address of a guide that moved, so old links
// still lead somewhere.
func movedPage(title string, lead string, path string) IsComponent {
	return Content(
		Headline(title),
		Lead(lead),
		RelatedLinks(RelatedLink{Title: "Go to " + title, Path: path}),
	)
}
