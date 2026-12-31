package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "lucide",
		Title:     "Lucide",
		Package:   "lu",
		Prefix:    "Lu",
		Summary:   "Clean, consistent outline icons on a 24-pixel grid, drawn with a 2-pixel stroke; the icons gomix components draw by default.",
		Upstream:  "Lucide",
		Address:   "https://lucide.dev",
		Version:   "0.545.0",
		Licence:   "ISC, with MIT for the icons derived from Feather",
		Attribution: []string{
			"ISC and MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: lucideExample,
	})
}

func lucideExample() IsComponent {
	return Div(
		LuHouse().Element().Style(W(6), H(6)),
		LuSearch().Element().Style(W(6), H(6)),
		LuBell().Element().Style(W(6), H(6), TextColor(TokenInkWarning)),
		LuHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
