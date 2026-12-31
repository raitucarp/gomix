package shortener

// layout frames every page: the shortener's name, the page, and a note.
func layout() IsComponent {
	return Container(
		Stack(
			Box(Link(Text("Snip")).Href(string(homePath))).AsHeader(),
			Box(Slot()).AsMain(),
			Box(StyledText(Text("Links are kept in memory and forgotten when the server restarts.")).ToneMuted()).AsFooter(),
		).Gap(10),
	).SizeMd().Component().Py(12).FontSans()
}
