package page

func init() {
	Register(DocumentationPage{
		Section: GettingStarted,
		Order:   1,
		Slug:    "",
		Title:   "Introduction",
		Summary: "What gomix is.",
		Content: introduction,
	})
}

func introduction() IsComponent {
	return Content(
		Headline("gomix"),
		Lead("A Go framework for building applications entirely in Go, starting with the web."),
		Paragraph("Pages, layouts, styles and interactivity are written as typed Go code and rendered to HTML on the server or generated as a static site, with no template language and no JavaScript build step."),

		Subheading("What you get"),
		Bullets(
			"Typed HTML: every HTML element is a Go builder.",
			"Utility styles that compile to scoped CSS containing only the rules a page uses.",
			"Design tokens and themes with dark mode, with colours from Radix Colors.",
			"Components styled by recipes, with behaviour from Alpine.js driven from Go.",
			"Server rendering or static generation, from the same code.",
		),

		Subheading("Status"),
		Paragraph("gomix is in early development, and APIs change between versions. This site is built with gomix; its reference pages come straight from the Go source."),
	)
}
