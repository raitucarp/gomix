package site

// sectionIndexSource is the file of every section's gallery.
const sectionIndexSource = "site/section_index.go"

// sectionIndex is the first page of a section that has no page of its
// own there: a gallery of the section's pages.
func sectionIndex(pages []DocumentationPage, section SiteSection) DocumentationPage {
	return DocumentationPage{
		Section:    section,
		Title:      section.Title.String(),
		Summary:    section.Summary.String(),
		SourceFile: sectionIndexSource,
		Content: func() IsComponent {
			var cards []IsComponent
			for _, page := range pagesIn(pages, section) {
				cards = append(cards, SectionGalleryCard(section, page.Title, page.Summary, page.Path()))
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
