package component

func init() {
	Register(ComponentPage{
		Name:        "Indicator",
		Summary:     "An element pinned to a corner or an edge of its nearest positioned ancestor, centred on it.",
		AlsoKnownAs: []string{"Float", "Corner badge"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicIndicator),
			Demonstrate("Placement", indicatorPlacement),
			Demonstrate("Offset", indicatorOffset),
			Demonstrate("Count on an icon", indicatorCount),
		},
		Playground: Play(playedIndicator, indicatorFrame, Choose("Offset", (*IndicatorRootComponent).Offset, 1, 2, 3)),
		Parts: []AnatomyPart{
			Anatomy("Indicator", "div", "Pinned to a corner or edge of the nearest positioned ancestor."),
		},
		Accessibility: []string{
			"An indicator is drawn over its parent but read after it, in source order. When it carries meaning, such as an unread count, say it in text too, for example in the parent's label.",
			"Start and end follow the text direction, so an indicator at the top end sits top left in right-to-left text.",
		},
	})
}

func basicIndicator() IsComponent {
	return Box(
		Center(Text("AL")).Circle(14).Component().BgColor(TokenSurfaceStrong).FontSemibold(),
		Indicator(Center(Text("3")).Circle(5).Component().BgColor(TokenInkInfo).TextColor(TokenInkInverse).TextXs().FontSemibold()),
	).Style(Relative(), InlineBlock())
}

func indicatorPlacement() IsComponent {
	return SimpleGrid(
		IndicatorPlacementSample(IndicatorPlacementTopStart), IndicatorPlacementSample(IndicatorPlacementTopCenter), IndicatorPlacementSample(IndicatorPlacementTopEnd),
		IndicatorPlacementSample(IndicatorPlacementMiddleStart), IndicatorPlacementSample(IndicatorPlacementMiddleCenter), IndicatorPlacementSample(IndicatorPlacementMiddleEnd),
		IndicatorPlacementSample(IndicatorPlacementBottomStart), IndicatorPlacementSample(IndicatorPlacementBottomCenter), IndicatorPlacementSample(IndicatorPlacementBottomEnd),
	).Columns(3).Gap(10).Component().Px(6).Py(6)
}

// IndicatorPlacementSample is a box with a dot pinned at placement.
func IndicatorPlacementSample(placement IndicatorPlacement) IsComponent {
	return Box(
		Indicator(Center(Text("•")).Circle(5).Component().BgColor(TokenInkInfo).TextColor(TokenInkInverse)).Placement(placement),
		Center(StyledText(Text(string(placement))).AsSpan().SizeXs().ToneMuted()).Component().HFull(),
	).Style(Relative(), H(20), BgColor(TokenSurfaceSoft), Border(), BorderColor(TokenEdge), RoundedMd())
}

func indicatorOffset() IsComponent {
	return Box(
		Center(Text("AL")).Circle(14).Component().BgColor(TokenSurfaceStrong).FontSemibold(),
		Indicator(Center().Circle(3).Component().BgColor(TokenInkSuccess).Border().BorderColor(TokenSurface)).PlacementBottomEnd().Offset(2),
	).Style(Relative(), InlineBlock())
}

func indicatorCount() IsComponent {
	return Box(
		Center(Text("Inbox")).Component().Px(4).Py(2).Border().BorderColor(TokenEdge).RoundedMd(),
		Indicator(Center(Text("12")).Component().Px(2).MinW(5).H(5).RoundedFull().TextXs().BgColor(TokenInkError).TextColor(TokenInkInverse)),
	).Style(Relative(), InlineBlock())
}

// playedIndicator is the count the playground pins.
func playedIndicator() *IndicatorRootComponent {
	return Indicator(Center(Text("3")).Circle(5).Component().BgColor(TokenInkInfo).TextColor(TokenInkInverse).TextXs().FontSemibold())
}

// indicatorFrame is the avatar the count is pinned to.
func indicatorFrame(count *IndicatorRootComponent) IsComponent {
	return Box(
		Center(Text("AL")).Circle(14).Component().BgColor(TokenSurfaceStrong).FontSemibold(),
		count,
	).Style(Relative(), InlineBlock())
}
