package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   10,
		Slug:    "landing",
		Title:   "Build a landing page",
		Summary: "A hero, a feature grid with icons, pricing and questions, for every screen size.",
		Content: landingTutorial,
	})
}

func landingTutorial() IsComponent {
	return Content(
		Headline("Build a landing page"),
		Lead("Tidewater is the product page of a to-do app: a hero that says what it is, six features with icons, three pricing plans and the questions visitors ask before they sign up. It reads well on a phone and on a wide screen."),
		Paragraph("The finished code is the module examples/tutorials/landing. Its doc.go includes the icons and Lucide icon packages, so every Lucide icon is a function such as LuListChecks, and the icon type is IconsIsIcon."),
		CodeListing(SourceFile(LandingSource, "doc.go")),

		Subheading("1. Responsive styles"),
		Paragraph("Utilities without a prefix apply to every screen; wrapped in Md they apply from the medium breakpoint up. Each section gets more vertical room, the headline grows from Text4xl to Text6xl, and the grids gain columns on wider screens."),
		CodeListing(SourceExcerpt(LandingSource, "style.go", "pageStyle")),

		Subheading("2. The hero"),
		Paragraph("The hero is a section with a short label, the headline, a sentence of detail and two links. The primary link is coloured with palette tokens, so it follows whichever palette the page chooses."),
		CodeListing(SourceExcerpt(LandingSource, "hero.go", "Hero")),

		Subheading("3. Features with icons"),
		Paragraph("A Lucide icon is an SVG element; its Element method returns it, ready to style like any other element. Width, height, padding and colour all apply, and the icon draws in the current text colour."),
		CodeListing(SourceExcerpt(LandingSource, "features.go", "Feature")),
		CodeListing(SourceExcerpt(LandingSource, "features.go", "features")),

		Subheading("4. Pricing"),
		Paragraph("Each plan is a value; the featured one gets a border and background from the palette, so it stands out without a colour of its own."),
		CodeListing(SourceExcerpt(LandingSource, "pricing.go", "Plan")),
		CodeListing(SourceExcerpt(LandingSource, "pricing.go", "PlanCard")),
		preview(LandingPlanCard(LandingPlan{Name: "Pro", Price: "€6 a month", Points: []string{"Everything in Personal", "All your devices", "Offline mode"}, Featured: true})),

		Subheading("5. Frequently asked questions"),
		Paragraph("The questions are an accordion with the enclosed variant, the first answer open by default."),
		CodeListing(SourceExcerpt(LandingSource, "questions.go", "questions")),

		Subheading("6. The page and its route"),
		Paragraph("The page stacks the sections and a footer, and SetPalette picks blue for all of them. The links in the hero jump to the sections by their Id."),
		CodeListing(SourceExcerpt(LandingSource, "home.go", "home")),
		Paragraph("There is a single page, so there is no layout; Use adds the accordion's keyboard behaviour."),
		CodeListing(SourceExcerpt(LandingSource, "routes.go", "Routes")),

		Subheading("7. Run it"),
		CodeListing(SourceFile(LandingSource, "cmd/landing/main.go")),
		CodeListing(landingRunCommands),
		Paragraph("Narrow the browser window to see the grids fold into one column."),
	)
}
