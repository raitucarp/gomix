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
		Gallery(
			tutorialCard("Build a blog", "/tutorials/blog/", "Pages, a shared layout, a route per post and a static build."),
			tutorialCard("Build a dashboard", "/tutorials/dashboard/", "A grid layout, stat cards, a table, a form, an accordion and an htmx fragment."),
			tutorialCard("Build a landing page", "/tutorials/landing/", "A hero, a feature grid with icons, pricing and questions, for every screen size."),
			tutorialCard("Theme an app", "/tutorials/theming/", "The Open Props preset, a palette of your own, a recipe for buttons, and dark mode."),
			tutorialCard("Build a chat", "/tutorials/chat/", "A support chat: htmx sends each message, and the answer is written word by word."),
		),
	)
}

// tutorialCard is a tutorial's card: its picture, its title and what it
// covers, linking to it.
func tutorialCard(title string, address LocationPath, covers string) IsComponent {
	return SectionGalleryCard(Tutorials, title, covers, address)
}
