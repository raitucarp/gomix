package theming

// home shows the theme at work: the buttons in every palette, and a card
// built from tokens.
func home(page *Page) IsComponent {
	content := Div(
		Div(
			H1(Text("Tide")).Element().Style(titleStyle...),
			P(Text("One theme, every palette, light and dark.")).Element().Style(leadStyle...),
		),
		Section(
			H2(Text("Buttons in every palette")).Element().Style(cardTitle...),
			P(Text("One recipe; the palette of the row chooses the colours.")).Element().Style(mutedText...),
			PaletteRows(),
		).Element().Style(cardStyle...),
		Section(
			H2(Text("A card made of tokens")).Element().Style(cardTitle...),
			P(Text("Its background, border and text are semantic tokens; its corners and shadow are Open Props tokens. Switch your system to dark mode and every colour follows.")).Element().Style(mutedText...),
			Div(
				ActionButton("Get started", ButtonSolid),
				ActionButton("Read the guide", ButtonOutline),
			).Element().Style(buttonRow...),
		).Element().Style(cardStyle...),
	).Element().Style(columnStyle...)

	app := Div(content).Element().Style(pageStyle...)
	SetPalette(app, PaletteBrand)
	return app
}
