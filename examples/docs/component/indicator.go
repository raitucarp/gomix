package component

func init() {
	Register(ComponentPage{
		Name:        "Indicator",
		Summary:     "An element pinned to a corner or an edge of its nearest positioned ancestor, centred on it.",
		AlsoKnownAs: []string{"Float", "Corner badge"},
		Examples: []Demonstration{
			Demonstrate("Placement", indicatorPlacement),
			Demonstrate("Offset", indicatorOffset),
			Demonstrate("Count on an icon", indicatorCount),
		},
		Parts: []AnatomyPart{
			Anatomy("Indicator", "div", "Pinned to a corner or edge of the nearest positioned ancestor."),
		},
		Accessibility: []string{
			"An indicator is drawn over its parent but read after it, in source order. When it carries meaning, such as an unread count, say it in text too, for example in the parent's label.",
			"Start and end follow the text direction, so an indicator at the top end sits top left in right-to-left text.",
		},
	})
}

func indicatorPlacement() IsComponent {
	return SimpleGrid(
		indicatorSample(IndicatorPlacementTopStart), indicatorSample(IndicatorPlacementTopCenter), indicatorSample(IndicatorPlacementTopEnd),
		indicatorSample(IndicatorPlacementMiddleStart), indicatorSample(IndicatorPlacementMiddleCenter), indicatorSample(IndicatorPlacementMiddleEnd),
		indicatorSample(IndicatorPlacementBottomStart), indicatorSample(IndicatorPlacementBottomCenter), indicatorSample(IndicatorPlacementBottomEnd),
	).Columns(3).Gap(10).Element().Style(Px(6), Py(6))
}

// indicatorSample is a box with a dot pinned at placement.
func indicatorSample(placement IndicatorPlacement) IsComponent {
	return Box(
		Indicator(Center(Text("•")).Circle(5).Element().Style(BgColor(TokenInkInfo), TextColor(TokenInkInverse))).Placement(placement),
		Center(Text(string(placement))).Element().Style(HFull(), TextXs(), TextColor(TokenInkSoft)),
	).Style(Relative(), H(20), BgColor(TokenSurfaceSoft), Border(), BorderColor(TokenEdge), RoundedMd())
}

func indicatorOffset() IsComponent {
	return Box(
		Center(Text("AL")).Circle(14).Element().Style(BgColor(TokenSurfaceStrong), FontSemibold()),
		Indicator(Center().Circle(3).Element().Style(BgColor(TokenInkSuccess), Border(), BorderColor(TokenSurface))).PlacementBottomEnd().Offset(2),
	).Style(Relative(), InlineBlock())
}

func indicatorCount() IsComponent {
	return Box(
		Center(Text("Inbox")).Element().Style(Px(4), Py(2), Border(), BorderColor(TokenEdge), RoundedMd()),
		Indicator(Center(Text("12")).Element().Style(Px(2), MinW(5), H(5), RoundedFull(), TextXs(), BgColor(TokenInkError), TextColor(TokenInkInverse))),
	).Style(Relative(), InlineBlock())
}
