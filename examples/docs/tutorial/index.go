package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   0,
		Slug:    "",
		Title:   "Tutorials",
		Summary: "Build complete apps step by step.",
		Content: tutorials,
	})
}

func tutorials() IsComponent {
	return Content(
		Headline("Tutorials"),
		Lead("Step-by-step builds of complete apps, each a runnable module in the repository."),
		Bullets(
			"A blog: pages, layouts, routing and static generation.",
			"A dashboard: forms, dialogs, tables and htmx fragments.",
			"A landing page: layout, typography, theming and responsive design.",
			"Theming an app: tokens, palettes, recipes and dark mode.",
		),
	)
}
