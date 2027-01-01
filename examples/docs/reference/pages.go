package reference

import "strings"

func init() {
	Register(DocumentationPage{
		Section: Reference,
		Slug:    "",
		Title:   "All packages",
		Summary: "The API of every public gomix package.",
		Content: index,
	})
	for order, documented := range packages {
		Register(DocumentationPage{
			Section:    Reference,
			Order:      order + 1,
			Group:      packageGroup(documented.Slug()),
			Slug:       documented.Slug(),
			Title:      documented.Slug(),
			ShortTitle: shortTitle(documented.Slug()),
			Summary:    summary(documented),
			Icon:       PackageIcon(documented.Path),
			Content:    func() IsComponent { return packagePage(documented) },
		})
	}
}

// groupPrefixes are the parts of a package's path its sidebar group
// already says: the Addons group lists addons/htmx as htmx.
var groupPrefixes = []string{"addons/", "components/"}

// shortTitle names a package in the sidebar without the prefix its group
// carries: button for components/button, htmx for addons/htmx. A core
// package, and the components package itself, keep their whole path.
func shortTitle(slug string) string {
	for _, prefix := range groupPrefixes {
		if short, found := strings.CutPrefix(slug, prefix); found {
			return short
		}
	}
	return ""
}

// packageGroup files a package under its part of the module in the
// sidebar: the addons, the components, or the core packages everything
// else is built on.
func packageGroup(slug string) *PageGroup {
	switch {
	case strings.HasPrefix(slug, "addons/"):
		return AddonsGroup
	case slug == "components" || strings.HasPrefix(slug, "components/"):
		return ComponentsGroup
	}
	return CorePackagesGroup
}
