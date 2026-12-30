package reference

import "strings"

// guidePage finds the page that teaches a package rather than listing it:
// the Button page for components/button, the htmx page for addons/htmx.
func guidePage(documented ReferencePackage) (DocumentationPage, bool) {
	section, name, found := strings.Cut(documented.Path, "/")
	if !found {
		return DocumentationPage{}, false
	}
	var taught SiteSection
	switch section {
	case "components":
		taught = Components
	case "addons":
		taught = Addons
	default:
		return DocumentationPage{}, false
	}
	for _, page := range Pages() {
		if page.Section == taught && bareName(page.Slug) == bareName(name) {
			return page, true
		}
	}
	return DocumentationPage{}, false
}

// bareName drops the dashes, underscores and slashes that tell a page's
// slug from its package's directory: checkbox-card and checkbox_card.
func bareName(name string) string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "", "/", "").Replace(name))
}
