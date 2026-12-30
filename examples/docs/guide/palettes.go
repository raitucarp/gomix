package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   3,
		Slug:    "palettes",
		Title:   "Colour palettes and tokens",
		Summary: "Semantic tokens and palettes that follow light and dark mode.",
		Content: palettes,
	})
}

func palettes() IsComponent {
	return Content(
		Headline("Colour palettes and tokens"),
		Lead("Components refer to colours by role, so one style serves every palette and both colour schemes."),
		Paragraph("Semantic tokens name a colour by what it is for: TokenSurface, TokenInk, TokenEdge, TokenInkError and so on; each also has a long name, such as TokenSurface. Palette tokens name a role within the palette in effect: TokenPaletteFill, TokenPaletteOnFill, TokenPaletteSurfaceSoft, TokenPaletteInk. Tokens are style values, so they go straight into BgColor, TextColor or BorderColor."),
		Paragraph("The colours come from Radix Colors: each palette is a 12-step Radix scale, and each token is a fixed step of it, so solid backgrounds, subtle tints, borders and text keep their contrast in every palette."),
		Paragraph("SetPalette chooses the palette for an element and everything inside it. Every token has a light and a dark value; the page follows the reader's colour scheme."),
		Example("Palette tokens", paletteSwatches),
		Example("Semantic tokens", semanticTokens),
	)
}

func paletteSwatches() IsComponent {
	row := Div().Element().Style(CssFlex(), Gap(3))
	for _, palette := range []Palette{PaletteBlue, PaletteGreen, PaletteOrange, PalettePink, PaletteYellow} {
		swatch := Div(Text(string(palette))).Element().Style(
			BgColor(TokenPaletteFill),
			TextColor(TokenPaletteOnFill),
			Px(4), Py(2), RoundedMd(),
		)
		SetPalette(swatch, palette)
		row.Children(swatch)
	}
	return row
}

func semanticTokens() IsComponent {
	return Div(
		P(Text("Text in TokenInk on TokenSurfaceCard.")).Element().Style(TextColor(TokenInk)),
		P(Text("Secondary text in TokenInkSoft.")).Element().Style(TextColor(TokenInkSoft)),
		P(Text("An error message in TokenInkError.")).Element().Style(TextColor(TokenInkError)),
	).Element().Style(
		BgColor(TokenSurfaceCard),
		Border(), BorderColor(TokenEdge),
		Px(5), Py(4), RoundedLg(),
	)
}
