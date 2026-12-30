package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "box-icons",
		Title:     "Boxicons",
		Package:   "bi",
		Prefix:    "Bi",
		Summary:   "Regular, solid (BiSolid…) and brand logo (BiLogo…) icons on a 24-pixel grid.",
		Upstream:  "Boxicons",
		Address:   "https://boxicons.com",
		Version:   "2.1.4",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"The logo icons depict trademarks of their owners: use them only to refer to those products and companies.",
		},
		Example: boxIconsExample,
	})
}

func boxIconsExample() IsComponent {
	return Div(
		BiHome().Element().Style(W(6), H(6)),
		BiSearch().Element().Style(W(6), H(6)),
		BiCog().Element().Style(W(6), H(6)),
		BiSolidHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
