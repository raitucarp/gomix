package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "fontawesome-5",
		Title:     "Font Awesome 5",
		Package:   "fa5",
		Prefix:    "Fa",
		Summary:   "Font Awesome Free 5: solid (FaSolid…), regular (Fa…) and brand (FaBrand…) icons.",
		Upstream:  "Font Awesome Free",
		Address:   "https://fontawesome.com/v5",
		Version:   "5.15.4",
		Licence:   "CC-BY-4.0",
		Attribution: []string{
			"CC BY 4.0: credit Font Awesome visibly, for example on your app's credits page, and keep the attribution comments inside the SVG files.",
			"The brand icons are trademarks of their owners.",
			"Font Awesome 5 and 6 declare many of the same names, such as FaBrandGithub: an app that includes both modules gets long prefixed aliases for those, so include one of them.",
		},
		Example: fontawesome5Example,
	})
}

func fontawesome5Example() IsComponent {
	return Div(
		FaSolidHome().Element().Style(W(6), H(6)),
		FaSolidSearch().Element().Style(W(6), H(6)),
		FaSolidCog().Element().Style(W(6), H(6)),
		FaSolidUserCircle().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
