package component

func init() {
	Register(ComponentPage{
		Name:        "AspectRatio",
		Summary:     "A frame that keeps a width to height ratio, with its child filling it.",
		AlsoKnownAs: []string{"Ratio", "Responsive embed"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicAspectRatio),
			Demonstrate("Ratios", aspectRatios),
			Demonstrate("Video", aspectRatioVideo),
		},
		Parts: []AnatomyPart{
			Anatomy("AspectRatio", "div", "Keeps the ratio; its child fills it, images and videos cropped to cover."),
		},
		Accessibility: []string{
			"The frame adds no role. Give images alternative text and embedded frames a title.",
		},
	})
}

func basicAspectRatio() IsComponent {
	return Box(
		AspectRatio(Center(Text("4:3")).Element().Style(BgColor(TokenSurfaceTint))),
	).Style(MaxW(80))
}

func aspectRatios() IsComponent {
	return SimpleGrid(
		AspectRatio(Center(Text("Square")).Element().Style(BgColor(TokenSurfaceTint))).RatioSquare(),
		AspectRatio(Center(Text("Portrait")).Element().Style(BgColor(TokenSurfaceTint))).RatioPortrait(),
		AspectRatio(Center(Text("Wide")).Element().Style(BgColor(TokenSurfaceTint))).RatioWide(),
		AspectRatio(Center(Text("Golden")).Element().Style(BgColor(TokenSurfaceTint))).RatioGolden(),
	).Columns(4).Gap(3).Element().Style(ItemsStart())
}

func aspectRatioVideo() IsComponent {
	return AspectRatio(
		Video().Controls().Element().Style(BgColor(TokenSurfaceStrong)),
	).RatioWide()
}
