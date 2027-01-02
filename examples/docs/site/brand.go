package site

// brand is the site's mark and name, linking to the home page.
func brand() IsComponent {
	return A(
		Image("/favicon.svg", "").Dimensions(28, 28).Eager().Element().Style(brandMarkStyle...),
		Span(Text("gomix")),
	).Href("/").Element().AriaLabelTranslation(SiteMessages.GomixHome()).Element().Style(brandStyle...)
}

var brandMarkStyle = []ApplyProp{W(7), H(7), ShrinkBy(Number(0))}

var brandStyle = []ApplyProp{
	CssFlex(), ItemsCenter(), Gap(2), TextLg(), FontBold(), TrackingTight(),
	TextColor(TokenInk), NoUnderline(),
}
