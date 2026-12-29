package theming

// shownPalettes are the palettes the page shows its buttons in: the brand
// palette first, then built-in ones.
var shownPalettes = []Palette{PaletteBrand, PaletteTeal, PalettePink, PaletteGray}

// PaletteRows shows the same three buttons in each palette. SetPalette
// is the only difference between the rows.
func PaletteRows() IsComponent {
	rows := Div().Element().Style(CssFlex(), FlexCol(), Gap(3))
	for _, palette := range shownPalettes {
		row := Div(
			Span(Text(string(palette))).Element().Style(paletteLabel...),
			ActionButton("Save", ButtonSolid),
			ActionButton("Preview", ButtonOutline),
			ActionButton("Cancel", ButtonGhost),
		).Element().Style(paletteRow...)
		SetPalette(row, palette)
		rows.Children(row)
	}
	return rows
}
