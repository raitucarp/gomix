package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "octicons",
		Title:     "Octicons",
		Package:   "octicons",
		Prefix:    "Go",
		Summary:   "GitHub's Primer icons, the ones GitHub's own interface uses.",
		Upstream:  "Octicons by GitHub",
		Address:   "https://primer.style/octicons",
		Version:   "about v19.19.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: octiconsExample,
	})
}

func octiconsExample() IsComponent {
	return Div(
		GoHome().Element().Style(W(6), H(6)),
		GoSearch().Element().Style(W(6), H(6)),
		GoGear().Element().Style(W(6), H(6)),
		GoHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
