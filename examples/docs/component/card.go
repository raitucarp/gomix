package component

func init() {
	Register(ComponentPage{
		Name:        "Card",
		Summary:     "A panel that groups the content and actions of one subject.",
		AlsoKnownAs: []string{"Panel", "Tile", "Card (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCard),
			Demonstrate("Variants", cardVariants),
			Demonstrate("Sizes", cardSizes),
			Demonstrate("With media", cardWithMedia),
			Demonstrate("Horizontal", horizontalCard),
		},
		Parts: []AnatomyPart{
			Anatomy("Card", "div", "The panel."),
			Anatomy("CardMedia", "div", "A picture at the top, or at the start of a horizontal card, edge to edge."),
			Anatomy("CardHeader", "div", "The title and description."),
			Anatomy("CardTitle", "h3", "The card's heading; Level sets another heading level."),
			Anatomy("CardDescription", "p", "A line about the subject, under the title."),
			Anatomy("CardBody", "div", "The main content."),
			Anatomy("CardFooter", "div", "Actions, at the end."),
		},
		Accessibility: []string{
			"The title is a real heading, so cards appear in the page's outline; set its level to fit the headings around it.",
			"A card is not itself interactive: put links and buttons inside it, so each action has its own name.",
		},
	})
}

func basicCard() IsComponent {
	return Card(
		CardHeader(
			CardTitle(Text("Team plan")),
			CardDescription(Text("For groups that build together.")),
		),
		CardBody(Text("Unlimited projects, shared themes and priority support.")),
		CardFooter(Button(Text("Upgrade")).Component().FontMedium()),
	)
}

func cardVariants() IsComponent {
	return SimpleGrid(
		CardComparisonSample("Outline").VariantOutline(),
		CardComparisonSample("Elevated").VariantElevated(),
		CardComparisonSample("Subtle").VariantSubtle(),
	).Columns(3).Gap(4)
}

func cardSizes() IsComponent {
	return SimpleGrid(
		CardComparisonSample("Small").SizeSmall(),
		CardComparisonSample("Medium").SizeMedium(),
		CardComparisonSample("Large").SizeLarge(),
	).Columns(3).Gap(4).Component().ItemsStart()
}

func cardWithMedia() IsComponent {
	return Card(
		CardMedia(Image("https://picsum.photos/id/29/640/360", "Mountains under a cloudy sky").AspectRatioVideo()),
		CardHeader(
			CardTitle(Text("Mountain retreat")),
			CardDescription(Text("Three nights in the Alps.")),
		),
		CardFooter(Text("From $480")),
	).Component().MaxW(80)
}

func horizontalCard() IsComponent {
	return Card(
		CardMedia(Image("https://picsum.photos/id/42/480/480", "A cup of coffee").AspectRatioSquare()),
		CardHeader(
			CardTitle(Text("Morning blend")),
			CardDescription(Text("Medium roast with notes of cocoa.")),
		),
		CardBody(Text("250 g, whole beans or ground.")),
	).OrientationHorizontal().Component().MaxW(128)
}

// CardComparisonSample is a card with a title and one line, for comparing looks.
func CardComparisonSample(title string) *CardRootComponent {
	return Card(
		CardHeader(CardTitle(Text(title))),
		CardBody(Text("Cards group the content of one subject.")),
	)
}
