package site

import (
	"path/filepath"
	"runtime"
	"sort"
)

// Publishable is anything that becomes a page: a DocumentationPage or a
// ComponentPage.
type Publishable interface {
	documentationPage() DocumentationPage
}

var registered []DocumentationPage

// Register adds a page to the site. Each page file calls it from init.
func Register(page Publishable) {
	registered = append(registered, withIcon(withSourceFile(page.documentationPage(), 2)))
}

// withIcon gives a page that sets no icon the one listed for its path.
func withIcon(page DocumentationPage) DocumentationPage {
	if page.Icon == nil {
		page.Icon = pageIcon(page.Path())
	}
	return page
}

// withSourceFile names the file of the caller that registered a page,
// depth frames up, as its package and file name: "addon/math.go".
func withSourceFile(page DocumentationPage, depth int) DocumentationPage {
	if page.SourceFile != "" {
		return page
	}
	if _, path, _, found := runtime.Caller(depth); found {
		path = filepath.ToSlash(path)
		page.SourceFile = filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
	}
	return page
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
