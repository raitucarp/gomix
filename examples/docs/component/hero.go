package component

func init() {
	Register(ComponentPage{
		Name:        "Hero",
		Summary:     "The top of a landing page: what the product is, in one sentence, and what a visitor can do next.",
		AlsoKnownAs: []string{"Jumbotron", "Masthead", "Header section"},
		Examples: []Demonstration{
			Demonstrate("Centered", centeredHero),
			Demonstrate("Split, with a picture", splitHero),
			Demonstrate("Sizes", heroSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Hero", "section", "Holds the text and the media."),
			Anatomy("HeroEyebrow", "p", "A short line above the title, in the palette's colour."),
			Anatomy("HeroTitle", "h1", "What the product is, in one sentence."),
			Anatomy("HeroDescription", "p", "What it does and for whom."),
			Anatomy("HeroActions", "div", "What a visitor can do next, the main action first."),
			Anatomy("HeroMedia", "div", "A picture or a demo: under the text when centered, beside it when split."),
		},
		Accessibility: []string{
			"The title is the page's first-level heading, so a page with a hero has no other h1.",
			"The media always follows the text in the page, so the text is read first whichever side the media shows on.",
			"Give a picture a text alternative that says what it shows, or an empty one when it only decorates.",
		},
	})
}

func centeredHero() IsComponent {
	return Hero(
		HeroEyebrow(Text("Plan your week")),
		HeroTitle(Text("Every task in one calm place")),
		HeroDescription(Text("Tidewater gathers your tasks, notes and deadlines into a single list, ordered by what matters today.")),
		HeroActions(
			Button(Text("Start for free")),
			Button(Text("See the features")).VariantOutline(),
		),
	)
}

func splitHero() IsComponent {
	return Hero(
		HeroEyebrow(Text("New: shared projects")),
		HeroTitle(Text("Plan together, without the meetings")),
		HeroDescription(Text("Share a project with your team and see who does what, as it happens.")),
		HeroActions(Button(Text("Try it with your team"))),
		HeroMedia(Image("https://picsum.photos/id/180/640/420", "A laptop and a notebook on a desk").AspectRatioLandscape().ShapeRounded()),
	).LayoutSplit().PaletteTeal()
}

func heroSizes() IsComponent {
	return Stack(
		HarbourHero().SizeSmall(),
		HarbourHero().SizeMedium(),
		HarbourHero().SizeLarge(),
	).Gap(4)
}

// HarbourHero is the hero the size example shows in each size.
func HarbourHero() *HeroRootComponent {
	return Hero(
		HeroTitle(Text("Ferries to every island")),
		HeroDescription(Text("Book a crossing in under a minute.")),
	)
}
