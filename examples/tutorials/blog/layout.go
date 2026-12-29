package blog

// layout is what every page of the blog shares: the header with the
// blog's name and navigation, the page itself in the slot, and the footer.
func layout() IsComponent {
	return Div(
		Div(
			Header(
				A(Text("Field Notes")).Href("/").Element().Style(brandStyle...),
				Nav(
					A(Text("About")).Href("/about").Element().Style(navigationLink...),
				),
			).Element().Style(headerStyle...),
			Main(Slot().Element()).Element().Style(mainStyle...),
			Footer(Text("Written by hand, built with gomix.")).Element().Style(footerStyle...),
		).Element().Style(columnStyle...),
	).Element().Style(pageStyle...)
}
