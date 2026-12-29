package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   2,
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
		Paragraph("Semantic tokens name a colour by what it is for: TokenBg, TokenFg, TokenBorder, TokenFgError and so on; each also has a long name, such as TokenBackground. Palette tokens name a role within the palette in effect: TokenPaletteSolid, TokenPaletteContrast, TokenPaletteSubtle, TokenPaletteFg. Tokens are style values, so they go straight into BgColor, TextColor or BorderColor."),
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
			BgColor(TokenPaletteSolid),
			TextColor(TokenPaletteContrast),
			Px(4), Py(2), RoundedMd(),
		)
		SetPalette(swatch, palette)
		row.Children(swatch)
	}
	return row
}

func semanticTokens() IsComponent {
	return Div(
		P(Text("Text in TokenFg on TokenBgPanel.")).Element().Style(TextColor(TokenFg)),
		P(Text("Secondary text in TokenFgMuted.")).Element().Style(TextColor(TokenFgMuted)),
		P(Text("An error message in TokenFgError.")).Element().Style(TextColor(TokenFgError)),
	).Element().Style(
		BgColor(TokenBgPanel),
		Border(), BorderColor(TokenBorder),
		Px(5), Py(4), RoundedLg(),
	)
}
