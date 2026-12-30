package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "fontawesome-6",
		Title:     "Font Awesome 6",
		Package:   "fa6",
		Prefix:    "Fa",
		Summary:   "Font Awesome Free 6: solid (FaSolid…), regular (Fa…) and brand (FaBrand…) icons, renamed and redrawn since version 5.",
		Upstream:  "Font Awesome Free",
		Address:   "https://fontawesome.com",
		Version:   "6.7.2",
		Licence:   "CC-BY-4.0",
		Attribution: []string{
			"CC BY 4.0: credit Font Awesome visibly, for example on your app's credits page, and keep the attribution comments inside the SVG files.",
			"The brand icons are trademarks of their owners.",
			"Font Awesome 5 and 6 declare many of the same names, such as FaBrandGithub: an app that includes both modules gets long prefixed aliases for those, so include one of them.",
		},
		Example: fontawesome6Example,
	})
}

func fontawesome6Example() IsComponent {
	return Div(
		FaSolidHouse().Element().Style(W(6), H(6)),
		FaSolidMagnifyingGlass().Element().Style(W(6), H(6)),
		FaSolidGear().Element().Style(W(6), H(6)),
		FaSolidCircleUser().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
