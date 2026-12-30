package component

func init() {
	Register(ComponentPage{
		Name:        "ColorSwatch",
		Summary:     "A chip that shows a colour, over a checkerboard when it is translucent.",
		AlsoKnownAs: []string{"Colour chip", "Colour sample"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicColorSwatch),
			Demonstrate("Sizes", colorSwatchSizes),
			Demonstrate("Shapes", colorSwatchShapes),
			Demonstrate("Translucent colours", translucentColorSwatches),
			Demonstrate("A palette", colorSwatchPalette),
		},
		Parts: []AnatomyPart{
			Anatomy("ColorSwatch", "span", "The chip: its text colour is the colour shown, painted over a checkerboard."),
		},
		Accessibility: []string{
			"The chip has the img role and is named by its colour value; Label gives it a friendlier name such as \"Ocean blue\".",
			"A hairline inside the edge keeps a colour close to the page background visible.",
		},
	})
}

func basicColorSwatch() IsComponent {
	return ColorSwatch("#3b82f6")
}

func colorSwatchSizes() IsComponent {
	return Div(
		ColorSwatch("#22c55e").SizeExtraExtraSmall(),
		ColorSwatch("#22c55e").SizeExtraSmall(),
		ColorSwatch("#22c55e").SizeSmall(),
		ColorSwatch("#22c55e").SizeMedium(),
		ColorSwatch("#22c55e").SizeLarge(),
		ColorSwatch("#22c55e").SizeExtraLarge(),
		ColorSwatch("#22c55e").SizeExtraExtraLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func colorSwatchShapes() IsComponent {
	return Div(
		ColorSwatch("#f97316").ShapeSquare().SizeExtraLarge(),
		ColorSwatch("#f97316").ShapeRounded().SizeExtraLarge(),
		ColorSwatch("#f97316").ShapeCircle().SizeExtraLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func translucentColorSwatches() IsComponent {
	return Div(
		ColorSwatch("rgb(239 68 68 / 1)").SizeExtraLarge(),
		ColorSwatch("rgb(239 68 68 / 0.6)").SizeExtraLarge(),
		ColorSwatch("rgb(239 68 68 / 0.3)").SizeExtraLarge(),
		ColorSwatch("transparent").SizeExtraLarge().Label("Transparent"),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func colorSwatchPalette() IsComponent {
	return Div(
		ColorSwatch("#0f172a").Label("Midnight").ShapeCircle().SizeLarge(),
		ColorSwatch("#0ea5e9").Label("Sky").ShapeCircle().SizeLarge(),
		ColorSwatch("#14b8a6").Label("Lagoon").ShapeCircle().SizeLarge(),
		ColorSwatch("#facc15").Label("Sunflower").ShapeCircle().SizeLarge(),
		ColorSwatch("#fb7185").Label("Coral").ShapeCircle().SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}
