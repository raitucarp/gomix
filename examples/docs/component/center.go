package component

func init() {
	Register(ComponentPage{
		Name:        "Center",
		Summary:     "Centres its children both ways; Square and Circle give it equal sides for icons, counts and initials.",
		AlsoKnownAs: []string{"Square", "Circle"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCenter),
			Demonstrate("Square and circle", centerShapes),
			Demonstrate("Inline", inlineCenter),
		},
		Parts: []AnatomyPart{
			Anatomy("Center", "div", "Centres its children horizontally and vertically."),
		},
		Accessibility: []string{
			"Center adds no role. When it frames an icon alone, give the icon or its control an accessible name.",
		},
	})
}

func basicCenter() IsComponent {
	return Center(
		Text("Drop files here to upload"),
	).Element().Style(H(32), Border(), BorderDashed(), BorderColor(TokenBorder), RoundedLg(), TextColor(TokenFgMuted))
}

func centerShapes() IsComponent {
	return HStack(
		Center(Text("12")).Square(10).Element().Style(BgColor(TokenBgMuted), RoundedMd()),
		Center(Text("AL")).Circle(10).Element().Style(BgColor(TokenBgEmphasized), FontSemibold()),
		Center(Text("3")).Circle(6).Element().Style(BgColor(TokenFgError), TextColor(TokenFgInverted), TextXs()),
	).Gap(4)
}

func inlineCenter() IsComponent {
	return P(
		Text("Read the "),
		Center(Text("guide")).Inline().Element().Style(Px(2), RoundedFull(), BgColor(TokenBgMuted), TextSm()),
		Text(" before you start."),
	)
}
