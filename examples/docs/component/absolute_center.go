package component

func init() {
	Register(ComponentPage{
		Name:        "AbsoluteCenter",
		Summary:     "An element positioned in the middle of its nearest positioned ancestor, along one axis or both.",
		AlsoKnownAs: []string{"Overlay centre", "Centred overlay"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicAbsoluteCenter),
			Demonstrate("Axis", absoluteCenterAxis),
			Demonstrate("Loading overlay", absoluteCenterOverlay),
		},
		Parts: []AnatomyPart{
			Anatomy("AbsoluteCenter", "div", "Positioned in the middle of the nearest positioned ancestor."),
		},
		Accessibility: []string{
			"An absolute center sits on top of other content; make sure it does not hide content that still needs to be read or reached.",
			"It centres with auto margins rather than a translation, so it stays centred in right-to-left text.",
		},
	})
}

func basicAbsoluteCenter() IsComponent {
	return Box(
		AbsoluteCenter(layoutTile("Centred")),
	).Style(Relative(), H(40), BgColor(TokenBgSubtle), RoundedLg())
}

func absoluteCenterAxis() IsComponent {
	return SimpleGrid(
		Box(AbsoluteCenter(layoutTile("Horizontal")).AxisHorizontal()).Style(Relative(), H(32), BgColor(TokenBgSubtle), RoundedLg()),
		Box(AbsoluteCenter(layoutTile("Vertical")).AxisVertical()).Style(Relative(), H(32), BgColor(TokenBgSubtle), RoundedLg()),
		Box(AbsoluteCenter(layoutTile("Both")).AxisBoth()).Style(Relative(), H(32), BgColor(TokenBgSubtle), RoundedLg()),
	).Columns(3).Gap(3)
}

func absoluteCenterOverlay() IsComponent {
	return Box(
		Stack(Text("Quarterly report"), Text("Revenue, costs and margins by region.")).Gap(1),
		AbsoluteCenter(Text("Loading...")).Element().Style(Px(3), Py(1), RoundedMd(), BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder)),
	).Style(Relative(), Px(5), Py(8), Border(), BorderColor(TokenBorder), RoundedLg(), TextColor(TokenFgMuted))
}
