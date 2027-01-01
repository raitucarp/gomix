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

// cataloguePage shows every documented component as a card, by category.
func cataloguePage() IsComponent {
	documented := map[string]DocumentationPage{}
	for _, page := range registered {
		if page.Section == Components && page.Slug != "" {
			documented[page.Title] = page
		}
	}
	blocks := []IsElement{
		Headline("Components"),
		Lead("Every Open UI component concept and the components common across UI libraries: one gomix component per concept, each live on its page."),
	}
	for _, category := range Catalogue {
		var cards []IsComponent
		for _, name := range category.Components {
			if page, found := documented[name]; found {
				cards = append(cards, GalleryCard(page.Title, page.Summary, page.Path(), LuBlocks(), MotionBlendLagoon))
			}
		}
		if len(cards) > 0 {
			blocks = append(blocks, Subheading(category.Group.Title), Motion(Gallery(cards...)).EntranceRise().Stagger(30))
		}
	}
	return Content(blocks...)
}
