package component

func init() {
	Register(ComponentPage{
		Name:        "Center",
		Summary:     "Centres its children both ways; Square and Circle give it equal sides for icons, counts and initials, and Absolute centres it over its positioned ancestor.",
		AlsoKnownAs: []string{"AbsoluteCenter", "Square", "Circle"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCenter),
			Demonstrate("A drop zone", centerDropZone),
			Demonstrate("Square and circle", centerShapes),
			Demonstrate("Inline", inlineCenter),
			Demonstrate("Absolute", centerAbsolute),
			Demonstrate("Absolute along one axis", centerAbsoluteAxis),
			Demonstrate("Loading overlay", centerAbsoluteOverlay),
		},
		Parts: []AnatomyPart{
			Anatomy("Center", "div or span", "Centres its children horizontally and vertically. It is a span when inline, so it can sit in a paragraph."),
		},
		Accessibility: []string{
			"Center adds no role. When it frames an icon alone, give the icon or its control an accessible name.",
			"An absolute center sits on top of other content; make sure it does not hide content that still needs to be read or reached.",
			"An absolute center centres with auto margins rather than a translation, so it stays centred in right-to-left text.",
		},
	})
}

func basicCenter() IsComponent {
	return Center(LayoutTile("Centred"))
}

func centerDropZone() IsComponent {
	return Center(
		Text("Drop files here to upload"),
	).Component().H(32).Border().BorderDashed().BorderColor(TokenEdge).RoundedLg().TextColor(TokenInkSoft)
}

func centerShapes() IsComponent {
	return HStack(
		Center(Text("12")).Square(10).Component().BgColor(TokenSurfaceTint).RoundedMd(),
		Center(Text("AL")).Circle(10).Component().BgColor(TokenSurfaceStrong).FontSemibold(),
		Center(Text("3")).Circle(6).Component().BgColor(TokenInkError).TextColor(TokenInkInverse).TextXs(),
	).Gap(4)
}

func inlineCenter() IsComponent {
	return StyledText(
		Text("Read the "),
		Center(Text("guide")).Inline().Component().Px(2).RoundedFull().BgColor(TokenSurfaceTint).TextSm(),
		Text(" before you start."),
	)
}

func centerAbsolute() IsComponent {
	return Box(
		Center(LayoutTile("Centred")).AbsoluteBoth(),
	).Style(Relative(), H(40), BgColor(TokenSurfaceSoft), RoundedLg())
}

func centerAbsoluteAxis() IsComponent {
	return SimpleGrid(
		Box(Center(LayoutTile("Horizontal")).AbsoluteHorizontal()).Style(Relative(), H(32), BgColor(TokenSurfaceSoft), RoundedLg()),
		Box(Center(LayoutTile("Vertical")).AbsoluteVertical()).Style(Relative(), H(32), BgColor(TokenSurfaceSoft), RoundedLg()),
		Box(Center(LayoutTile("Both")).AbsoluteBoth()).Style(Relative(), H(32), BgColor(TokenSurfaceSoft), RoundedLg()),
	).Columns(3).Gap(3)
}

func centerAbsoluteOverlay() IsComponent {
	return Box(
		Stack(StyledText(Text("Quarterly report")), StyledText(Text("Revenue, costs and margins by region."))).Gap(1),
		Center(Text("Loading...")).AbsoluteBoth().Component().Px(3).Py(1).RoundedMd().BgColor(TokenSurfaceCard).Border().BorderColor(TokenEdge),
	).Style(Relative(), Px(5), Py(8), Border(), BorderColor(TokenEdge), RoundedLg(), TextColor(TokenInkSoft))
}
