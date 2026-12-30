package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "icons8-line-awesome",
		Title:     "Line Awesome",
		Package:   "lia",
		Prefix:    "Lia",
		Summary:   "Icons8's line-style take on Font Awesome: regular and solid (…Solid) icons and brands, named after Font Awesome Free 5.11.2.",
		Upstream:  "Line Awesome by Icons8",
		Address:   "https://icons8.com/line-awesome",
		Version:   "default branch",
		Licence:   "MIT OR LicenseRef-Good-Boy",
		Attribution: []string{
			"Upstream offers the MIT licence or the Good Boy License.",
			"The brand icons are trademarks of their owners.",
		},
		Example: icons8LineAwesomeExample,
	})
}

func icons8LineAwesomeExample() IsComponent {
	return Div(
		LiaHomeSolid().Element().Style(W(6), H(6)),
		LiaSearchSolid().Element().Style(W(6), H(6)),
		LiaCogSolid().Element().Style(W(6), H(6)),
		LiaHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
