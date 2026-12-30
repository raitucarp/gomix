package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "line-icons",
		Title:     "Lineicons",
		Package:   "li",
		Prefix:    "Li",
		Summary:   "The free Lineicons set: line icons and brand logos.",
		Upstream:  "Lineicons",
		Address:   "https://lineicons.com",
		Version:   "default branch",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"The brand logos are trademarks of their owners.",
		},
		Example: lineIconsExample,
	})
}

func lineIconsExample() IsComponent {
	return Div(
		LiHome2().Element().Style(W(6), H(6)),
		LiSearch1().Element().Style(W(6), H(6)),
		LiGear1().Element().Style(W(6), H(6)),
		LiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
