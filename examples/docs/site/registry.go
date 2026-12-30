package site

import "sort"

// Publishable is anything that becomes a page: a DocumentationPage or a
// ComponentPage.
type Publishable interface {
	documentationPage() DocumentationPage
}

var registered []DocumentationPage

// Register adds a page to the site. Each page file calls it from init.
func Register(page Publishable) {
	registered = append(registered, page.documentationPage())
}

// Pages returns every page in navigation order: by section, then by
// order, then by title.
func Pages() []DocumentationPage {
	pages := append([]DocumentationPage{}, registered...)
	position := map[SiteSection]int{}
	for index, section := range sections {
		position[section] = index
	}
	sort.SliceStable(pages, func(i, j int) bool {
		if position[pages[i].Section] != position[pages[j].Section] {
			return position[pages[i].Section] < position[pages[j].Section]
		}
		if pages[i].Order != pages[j].Order {
			return pages[i].Order < pages[j].Order
		}
		return pages[i].Title < pages[j].Title
	})
	return pages
}

// pagesIn returns the pages of one section.
func pagesIn(pages []DocumentationPage, section SiteSection) []DocumentationPage {
	var found []DocumentationPage
	for _, page := range pages {
		if page.Section == section {
			found = append(found, page)
		}
	}
	return found
}
