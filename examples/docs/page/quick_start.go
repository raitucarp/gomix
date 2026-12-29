package page

func init() {
	Register(DocumentationPage{
		Section: GettingStarted,
		Order:   2,
		Slug:    "quick-start",
		Title:   "Quick start",
		Summary: "Install gomix and serve a first page.",
		Content: quickStart,
	})
}

func quickStart() IsComponent {
	return Content(
		Headline("Quick start"),
		Lead("Install gomix, write one page, and serve it."),

		Subheading("Install"),
		CodeListing(installCommand),

		Subheading("Write main.go"),
		Paragraph("gomix code is written without package qualifiers: every element, style, component and option is available by its own name, through a generated alias.go."),
		CodeListing(firstProgram),

		Subheading("Run"),
		CodeListing(runCommands),
		Paragraph("To generate a static site instead, replace Port(3000) with Static(\"./dist\")."),
	)
}
