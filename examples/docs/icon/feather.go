package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "feather",
		Title:     "Feather",
		Package:   "fi",
		Prefix:    "Fi",
		Summary:   "Simply drawn 24-pixel outline icons with a 2-pixel stroke: the set Lucide grew from.",
		Upstream:  "Feather",
		Address:   "https://feathericons.com",
		Version:   "v4.29.2",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: featherExample,
	})
}

func featherExample() IsComponent {
	return Div(
		FiHome().Element().Style(W(6), H(6)),
		FiSearch().Element().Style(W(6), H(6)),
		FiSettings().Element().Style(W(6), H(6)),
		FiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
