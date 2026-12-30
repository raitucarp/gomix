package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "tabler-icons",
		Title:     "Tabler Icons",
		Package:   "tb",
		Prefix:    "Tb",
		Summary:   "Nearly six thousand 24-pixel outline icons with a 2-pixel stroke, many with a filled form (…Filled).",
		Upstream:  "Tabler Icons",
		Address:   "https://tabler.io/icons",
		Version:   "v3.35.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: tablerIconsExample,
	})
}

func tablerIconsExample() IsComponent {
	return Div(
		TbHome().Element().Style(W(6), H(6)),
		TbSearch().Element().Style(W(6), H(6)),
		TbSettings().Element().Style(W(6), H(6)),
		TbHeartFilled().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
