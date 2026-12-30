package site

// sectionIndex is the first page of a section that has no page of its
// own there: a gallery of the section's pages.
func sectionIndex(pages []DocumentationPage, section SiteSection) DocumentationPage {
	return DocumentationPage{
		Section:    section,
		Title:      section.Title,
		Summary:    section.Summary,
		SourceFile: "site/section_index.go",
		Content: func() IsComponent {
			var cards []IsComponent
			for _, page := range pagesIn(pages, section) {
				cards = append(cards, GalleryCard(page.Title, page.Summary, page.Path(), sectionIcon(section), sectionBlend(section)))
			}
			return Content(
				Headline(section.Title),
				Lead(section.Summary),
				Motion(Gallery(cards...)).EntranceRise().Stagger(40),
			)
		},
	}
}

// hasIndex reports whether a section has a page at its own path.
func hasIndex(pages []DocumentationPage, section SiteSection) bool {
	for _, page := range pagesIn(pages, section) {
		if page.Slug == "" {
			return true
		}
	}
	return false
}
