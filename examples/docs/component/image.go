package component

func init() {
	Register(ComponentPage{
		Name:        "Image",
		Summary:     "A picture that keeps its shape while it loads, with a fallback when it fails.",
		AlsoKnownAs: []string{"Picture", "Img", "Image (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicImage),
			Demonstrate("Aspect ratio", imageAspectRatios),
			Demonstrate("Fit", imageFits),
			Demonstrate("Shapes", imageShapes),
			Demonstrate("Fallback", imageFallback),
			Demonstrate("Responsive sources", responsiveImage),
		},
		Parts: []AnatomyPart{
			Anatomy("Image", "span", "The frame, which keeps the aspect ratio and shape."),
			Anatomy("image", "img", "The picture, loaded lazily unless Eager is set."),
			Anatomy("fallback", "span", "Shown in place of the picture when it fails to load."),
		},
		Accessibility: []string{
			"Every image takes an alternative text; give an empty one for a purely decorative picture, so it is skipped.",
			"The fallback is hidden from assistive technology, which reads the picture's alternative text instead.",
			"Width and height, or an aspect ratio, reserve the picture's space, so the page does not jump while it loads.",
		},
	})
}

func basicImage() IsComponent {
	return Image("https://picsum.photos/id/1015/640/400", "A river between cliffs").Dimensions(640, 400).ShapeRounded()
}

func imageAspectRatios() IsComponent {
	return SimpleGrid(
		Image("https://picsum.photos/id/1025/400/400", "A pug in a blanket").AspectRatioSquare(),
		Image("https://picsum.photos/id/1025/400/400", "A pug in a blanket").AspectRatioLandscape(),
		Image("https://picsum.photos/id/1025/400/400", "A pug in a blanket").AspectRatioVideo(),
	).Columns(3).Gap(4).Component().ItemsStart()
}

func imageFits() IsComponent {
	return SimpleGrid(
		Image("https://picsum.photos/id/1062/400/600", "A dog in a scarf").AspectRatioSquare().FitCover(),
		Image("https://picsum.photos/id/1062/400/600", "A dog in a scarf").AspectRatioSquare().FitContain(),
		Image("https://picsum.photos/id/1062/400/600", "A dog in a scarf").AspectRatioSquare().FitFill(),
	).Columns(3).Gap(4)
}

func imageShapes() IsComponent {
	return SimpleGrid(
		Image("https://picsum.photos/id/1074/300/300", "A lioness").AspectRatioSquare().ShapeSquare(),
		Image("https://picsum.photos/id/1074/300/300", "A lioness").AspectRatioSquare().ShapeRounded(),
		Image("https://picsum.photos/id/1074/300/300", "A lioness").AspectRatioSquare().ShapeCircle(),
	).Columns(3).Gap(4).Component().MaxW(128)
}

func imageFallback() IsComponent {
	return SimpleGrid(
		Image("/missing-picture.jpg", "A picture that is missing").AspectRatioLandscape().ShapeRounded().Fallback(),
		Image("/missing-picture.jpg", "A picture that is missing").AspectRatioLandscape().ShapeRounded().Fallback(Text("No picture yet")),
	).Columns(2).Gap(4)
}

func responsiveImage() IsComponent {
	return Image("https://picsum.photos/id/1039/1200/600", "A waterfall in a forest").
		Sources(
			Sources().Width("https://picsum.photos/id/1039/600/300", 600).Width("https://picsum.photos/id/1039/1200/600", 1200),
			Sizes().When(Media().MaximumWidth(Rem(40)), ViewportWidth(100)).Otherwise(Rem(40)),
		).
		AspectRatioWide().ShapeRounded()
}
