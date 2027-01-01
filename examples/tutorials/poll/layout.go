package poll

// layout is what both pages share: a narrow column with the poll's name
// above the page and a line below it. Every piece is a component, so the
// layout follows the theme and the reader's light or dark scheme; style
// props on Component, such as Py, adjust a component where it is used.
func layout() IsComponent {
	return Container(
		Stack(
			Box(Link(Text("Show of hands")).Href(string(ballotPath))).AsHeader(),
			Box(Slot()).AsMain(),
			Box(StyledText(Text("Votes are counted in memory and reset when the server restarts.")).ToneMuted()).AsFooter(),
		).Gap(10),
	).SizeSm().Component().Py(12).FontSans()
}
