package utility

func init() {
	Register(DocumentationPage{
		Section: Styles,
		Order:   3,
		Slug:    "tokens",
		Title:   "Theme tokens",
		Summary: "The spacing scale, named steps, colour scales and semantic tokens behind the utilities.",
		Content: tokensPage,
	})
}

func tokensPage() IsComponent {
	return Content(
		Headline("Theme tokens"),
		Lead("The spacing scale, the named steps, the colour scales and the tokens that name a colour by its role."),
		Paragraph("Utilities read the theme through CSS variables, so changing the theme restyles every utility that uses it. The spacing scale is one variable, --spacing; radii, type sizes, shadows and breakpoints are named steps. Colours come two ways: a colour scale and a step, such as BgBlue(500), or a token that names a colour by its role. The scales are Radix Colors, each with twelve steps named 25, 50 and 100 to 950, and alpha and dark versions of each, and the eight Tailwind CSS palettes Radix has no match for, emerald, fuchsia, rose, zinc, neutral, stone, mist and taupe, with steps 50 to 950, such as BgEmerald(500)."),
		Paragraph("Semantic tokens (TokenSurface, TokenInk, TokenEdge, TokenInkSoft, TokenSurfaceCard and more) have a light and a dark value each, so they follow the colour scheme. Palette tokens (TokenPaletteFill, TokenPaletteOnFill, TokenPaletteSurfaceSoft, TokenPaletteInk) take their colours from the palette that SetPalette chose for the element or an ancestor. Every token also has a long name, such as TokenSurfaceTint for TokenSurfaceTint."),
		Example("Steps of the theme", themeSteps),
		Example("One style in three palettes", paletteTokens),
		RelatedLinks(
			RelatedLink{Title: "Colour palettes and tokens", Path: "/guides/palettes"},
			RelatedLink{Title: "Theming: change the variables behind the utilities", Path: "/guides/theming"},
		),
	)
}
