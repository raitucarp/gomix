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
		Lead("Step-by-step builds of complete apps. Each is a runnable module in the repository under examples/tutorials, and every step quotes its code exactly."),
		tutorialList(
			tutorialLink("Build a blog", "/tutorials/blog", "pages, a shared layout, a route per post and a static build."),
			tutorialLink("Build a dashboard", "/tutorials/dashboard", "a grid layout, stat cards, a table, a form, an accordion and an htmx fragment."),
			tutorialLink("Build a landing page", "/tutorials/landing", "a hero, a feature grid with icons, pricing and questions, for every screen size."),
			tutorialLink("Theme an app", "/tutorials/theming", "the Open Props preset, a palette of your own, a recipe for buttons, and dark mode."),
		),
	)
}

// tutorialList lists the tutorials.
func tutorialList(items ...IsElement) *HtmlElement {
	return Ul(items...).Element().Style(ListDisc(), Pl(6), CssFlex(), FlexCol(), Gap(2), Leading(7))
}

// tutorialLink is one entry of the list: the tutorial's title, linked,
// and what it covers.
func tutorialLink(title string, address string, covers string) *HtmlElement {
	return Li(
		A(Text(title)).Href(address).Element().Style(FontSemibold(), TextColor(TokenPaletteInk)),
		Text(": "+covers),
	).Element()
}
