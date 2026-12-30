package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "iconoir",
		Title:     "Iconoir",
		Package:   "ico",
		Prefix:    "Ico",
		Summary:   "A large open set of outline icons with a 1.5-pixel stroke on a 24-pixel grid.",
		Upstream:  "Iconoir",
		Address:   "https://iconoir.com",
		Version:   "v7.11.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: iconoirExample,
	})
}

func iconoirExample() IsComponent {
	return Div(
		IcoHome().Element().Style(W(6), H(6)),
		IcoSearch().Element().Style(W(6), H(6)),
		IcoSettings().Element().Style(W(6), H(6)),
		IcoHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
