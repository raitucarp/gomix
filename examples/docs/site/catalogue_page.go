package site

func init() {
	Register(DocumentationPage{
		Section: Components,
		Order:   0,
		Slug:    "",
		Title:   "All components",
		Summary: "Every gomix component, by category.",
		Content: cataloguePage,
	})
}

// cataloguePage lists every component; those with a page are links.
func cataloguePage() IsComponent {
	documented := map[string]LocationPath{}
	for _, page := range registered {
		if page.Section == Components && page.Slug != "" {
			documented[page.Title] = page.Path()
		}
	}
	blocks := []IsElement{
		Headline("Components"),
		Lead("Every Open UI component concept and the components common across UI libraries: one gomix component per concept."),
	}
	for _, category := range Catalogue {
		chips := Ul().Element().Style(chipListStyle...)
		for _, name := range category.Components {
			if address, found := documented[name]; found {
				chips.Children(Li(A(Text(name)).Href(string(address)).Element().Style(chipLinkStyle...)))
			} else {
				chips.Children(Li(Span(Text(name)).Element().Style(chipStyle...)))
			}
		}
		blocks = append(blocks, Subheading(category.Title), chips)
	}
	return Content(blocks...)
}
