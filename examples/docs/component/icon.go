package component

func init() {
	Register(ComponentPage{
		Name:        "Icon",
		Summary:     "A small picture that stands for an action or an idea, sized and coloured like text.",
		AlsoKnownAs: []string{"Glyph", "Symbol", "Icon (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicIcon),
			Demonstrate("Sizes", iconSizes),
			Demonstrate("Colours", iconColours),
			Demonstrate("Palettes", iconPalettes),
			Demonstrate("Rotate and flip", iconTransforms),
			Demonstrate("Spinning", spinningIcon),
			Demonstrate("Component glyphs", iconGlyphs),
			Demonstrate("Meaningful on its own", labelledIcon),
		},
		Parts: []AnatomyPart{
			Anatomy("Icon", "svg", "The icon itself: any icon from a gomix icon module, a component glyph or an svg element."),
		},
		Accessibility: []string{
			"Icons are decorative by default: hidden from assistive technology, and never focused, so the text beside them is read alone.",
			"An icon that carries meaning with no text next to it needs Label, which makes it an image named by the label.",
			"A spinning icon only spins for readers who have not asked for reduced motion.",
		},
	})
}

func basicIcon() IsComponent {
	return Icon(LuHeart())
}

func iconSizes() IsComponent {
	return HStack(
		Icon(LuRocket()).SizeExtraSmall(),
		Icon(LuRocket()).SizeSmall(),
		Icon(LuRocket()).SizeMedium(),
		Icon(LuRocket()).SizeLarge(),
		Icon(LuRocket()).SizeExtraLarge(),
		Icon(LuRocket()).SizeExtraExtraLarge(),
	).Gap(4)
}

func iconColours() IsComponent {
	return HStack(
		Icon(LuCircleCheck()).ColorSuccess(),
		Icon(LuTriangleAlert()).ColorWarning(),
		Icon(LuCircleX()).ColorError(),
		Icon(LuInfo()).ColorInfo(),
		Icon(LuCircleQuestionMark()).ColorMuted(),
	).Gap(4).Component().TextXl()
}

func iconPalettes() IsComponent {
	return HStack(
		Icon(LuStar()).PaletteYellow(),
		Icon(LuLeaf()).PaletteGreen(),
		Icon(LuDroplet()).PaletteBlue(),
		Icon(LuFlame()).PaletteOrange(),
		Icon(LuGem()).PalettePurple(),
	).Gap(4).Component().Text2xl()
}

func iconTransforms() IsComponent {
	return HStack(
		Icon(LuArrowRight()),
		Icon(LuArrowRight()).Rotate90(),
		Icon(LuArrowRight()).Rotate180(),
		Icon(LuArrowRight()).Rotate270(),
		Icon(LuQuote()).FlipHorizontal(),
	).Gap(4).Component().Text2xl()
}

func spinningIcon() IsComponent {
	return HStack(
		Icon(LuLoaderCircle()).Spin(),
		StyledText(Text("Loading…")).AsSpan(),
	).Gap(2)
}

func iconGlyphs() IsComponent {
	return HStack(
		IconGlyph(GlyphCheck),
		IconGlyph(GlyphClose),
		IconGlyph(GlyphCopy),
		IconGlyph(GlyphChevronDown),
		IconGlyph(GlyphStar),
	).Gap(4).Component().TextXl()
}

func labelledIcon() IsComponent {
	return Icon(LuTriangleAlert()).Label("Warning").ColorWarning().SizeLarge()
}
