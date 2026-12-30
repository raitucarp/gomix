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
	return Div(
		Icon(LuRocket()).SizeExtraSmall(),
		Icon(LuRocket()).SizeSmall(),
		Icon(LuRocket()).SizeMedium(),
		Icon(LuRocket()).SizeLarge(),
		Icon(LuRocket()).SizeExtraLarge(),
		Icon(LuRocket()).SizeExtraExtraLarge(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}

func iconColours() IsComponent {
	return Div(
		Icon(LuCircleCheck()).ColorSuccess(),
		Icon(LuTriangleAlert()).ColorWarning(),
		Icon(LuCircleX()).ColorError(),
		Icon(LuInfo()).ColorInfo(),
		Icon(LuCircleQuestionMark()).ColorMuted(),
	).Element().Style(CssFlex(), Gap(4), TextXl())
}

func iconPalettes() IsComponent {
	return Div(
		Icon(LuStar()).PaletteYellow(),
		Icon(LuLeaf()).PaletteGreen(),
		Icon(LuDroplet()).PaletteBlue(),
		Icon(LuFlame()).PaletteOrange(),
		Icon(LuGem()).PalettePurple(),
	).Element().Style(CssFlex(), Gap(4), Text2xl())
}

func iconTransforms() IsComponent {
	return Div(
		Icon(LuArrowRight()),
		Icon(LuArrowRight()).Rotate90(),
		Icon(LuArrowRight()).Rotate180(),
		Icon(LuArrowRight()).Rotate270(),
		Icon(LuQuote()).FlipHorizontal(),
	).Element().Style(CssFlex(), Gap(4), Text2xl())
}

func spinningIcon() IsComponent {
	return Div(
		Icon(LuLoaderCircle()).Spin(),
		Span(Text("Loading…")),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(2))
}

func iconGlyphs() IsComponent {
	return Div(
		IconGlyph(GlyphCheck),
		IconGlyph(GlyphClose),
		IconGlyph(GlyphCopy),
		IconGlyph(GlyphChevronDown),
		IconGlyph(GlyphStar),
	).Element().Style(CssFlex(), Gap(4), TextXl())
}

func labelledIcon() IsComponent {
	return Icon(LuTriangleAlert()).Label("Warning").ColorWarning().SizeLarge()
}
