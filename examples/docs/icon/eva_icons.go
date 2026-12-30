package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "eva-icons",
		Title:     "Eva Icons",
		Package:   "ev",
		Prefix:    "Ev",
		Summary:   "Outline (…Outline) and filled icons in the style of the Eva Design System, on a 24-pixel grid.",
		Upstream:  "Eva Icons",
		Address:   "https://akveo.github.io/eva-icons",
		Version:   "1.1.3",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: evaIconsExample,
	})
}

func evaIconsExample() IsComponent {
	return Div(
		EvHomeOutline().Element().Style(W(6), H(6)),
		EvSearchOutline().Element().Style(W(6), H(6)),
		EvSettingsOutline().Element().Style(W(6), H(6)),
		EvHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
