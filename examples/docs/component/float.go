package component

func init() {
	Register(ComponentPage{
		Name:        "Float",
		Summary:     "An element pinned to a corner or an edge of its nearest positioned ancestor, centred on it.",
		AlsoKnownAs: []string{"Indicator", "Corner badge"},
		Examples: []Demonstration{
			Demonstrate("Placement", floatPlacement),
			Demonstrate("Offset", floatOffset),
			Demonstrate("Count on an icon", floatCount),
		},
		Parts: []AnatomyPart{
			Anatomy("Float", "div", "Pinned to a corner or edge of the nearest positioned ancestor."),
		},
		Accessibility: []string{
			"A float is drawn over its parent but read after it, in source order. When it carries meaning, such as an unread count, say it in text too, for example in the parent's label.",
			"Start and end follow the text direction, so a float at the top end sits top left in right-to-left text.",
		},
	})
}

func floatPlacement() IsComponent {
	return SimpleGrid(
		floatSample(FloatPlacementTopStart), floatSample(FloatPlacementTopCenter), floatSample(FloatPlacementTopEnd),
		floatSample(FloatPlacementMiddleStart), floatSample(FloatPlacementMiddleCenter), floatSample(FloatPlacementMiddleEnd),
		floatSample(FloatPlacementBottomStart), floatSample(FloatPlacementBottomCenter), floatSample(FloatPlacementBottomEnd),
	).Columns(3).Gap(10).Element().Style(Px(6), Py(6))
}

// floatSample is a box with a dot floated at placement.
func floatSample(placement FloatPlacement) IsComponent {
	return Box(
		Float(Center(Text("•")).Circle(5).Element().Style(BgColor(TokenFgInfo), TextColor(TokenFgInverted))).Placement(placement),
		Center(Text(string(placement))).Element().Style(HFull(), TextXs(), TextColor(TokenFgMuted)),
	).Style(Relative(), H(20), BgColor(TokenBgSubtle), Border(), BorderColor(TokenBorder), RoundedMd())
}

func floatOffset() IsComponent {
	return Box(
		Center(Text("AL")).Circle(14).Element().Style(BgColor(TokenBgEmphasized), FontSemibold()),
		Float(Center().Circle(3).Element().Style(BgColor(TokenFgSuccess), Border(), BorderColor(TokenBg))).PlacementBottomEnd().Offset(2),
	).Style(Relative(), InlineBlock())
}

func floatCount() IsComponent {
	return Box(
		Center(Text("Inbox")).Element().Style(Px(4), Py(2), Border(), BorderColor(TokenBorder), RoundedMd()),
		Float(Center(Text("12")).Element().Style(Px(2), MinW(5), H(5), RoundedFull(), TextXs(), BgColor(TokenFgError), TextColor(TokenFgInverted))),
	).Style(Relative(), InlineBlock())
}
