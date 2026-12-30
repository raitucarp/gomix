package landing

// home is the whole landing page, in the blue palette.
func home(page *Page) IsComponent {
	landing := Div(
		Hero(),
		features(),
		pricing(),
		questions(),
		Footer(Text("© 2026 Tidewater. Made with gomix.")).Element().Style(footerStyle...),
	).Element().Style(pageStyle...)
	SetPalette(landing, PaletteBlue)
	return landing
}
