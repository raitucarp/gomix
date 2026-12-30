package reference

import (
	"strconv"
	"strings"
)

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
			Section: Reference,
			Order:   order + 1,
			Group:   packageGroup(documented.Slug()),
			Slug:    documented.Slug(),
			Title:   documented.Slug(),
			Summary: summary(documented),
			Content: func() IsComponent { return packagePage(documented) },
		})
	}
}

// packageGroup files a package under its part of the module in the
// sidebar: the addons, the components, or the core packages everything
// else is built on.
func packageGroup(slug string) string {
	switch {
	case strings.HasPrefix(slug, "addons/"):
		return "Addons"
	case slug == "components" || strings.HasPrefix(slug, "components/"):
		return "Components"
	}
	return "Core packages"
}

func index() IsComponent {
	var rows [][]string
	for _, documented := range packages {
		rows = append(rows, []string{documented.ImportPath(), strconv.Itoa(documented.Declarations()), documented.Synopsis})
	}
	return Content(
		Headline("Reference"),
		Lead("Generated from the Go source when the site is built, so it always matches the code."),
		DataTable([]string{"Package", "Declarations", "Summary"}, rows...),
	)
}
