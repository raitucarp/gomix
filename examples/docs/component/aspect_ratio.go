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
	return AspectRatio(Center(Text("4:3")).Component().BgColor(TokenSurfaceTint))
}

func aspectRatios() IsComponent {
	return SimpleGrid(
		AspectRatio(Center(Text("Square")).Component().BgColor(TokenSurfaceTint)).RatioSquare(),
		AspectRatio(Center(Text("Portrait")).Component().BgColor(TokenSurfaceTint)).RatioPortrait(),
		AspectRatio(Center(Text("Wide")).Component().BgColor(TokenSurfaceTint)).RatioWide(),
		AspectRatio(Center(Text("Golden")).Component().BgColor(TokenSurfaceTint)).RatioGolden(),
	).Columns(4).Gap(3).Component().ItemsStart()
}

func aspectRatioVideo() IsComponent {
	return AspectRatio(
		Image("https://picsum.photos/id/29/1280/720", "Mountains under a cloudy sky").FitCover(),
	).RatioWide()
}
