package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "phospor",
		Title:     "Phosphor",
		Package:   "pi",
		Prefix:    "Pi",
		Summary:   "A flexible family of icons in six weights: thin, light, regular, bold, fill and duotone (PiHouseThin to PiHouseDuotone).",
		Upstream:  "Phosphor Icons",
		Address:   "https://phosphoricons.com",
		Version:   "2.1.1",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"The module's directory is spelled phospor, without the h.",
		},
		Example: phosporExample,
	})
}

func phosporExample() IsComponent {
	return Div(
		PiHouse().Element().Style(W(6), H(6)),
		PiHouseBold().Element().Style(W(6), H(6)),
		PiHouseFill().Element().Style(W(6), H(6)),
		PiHouseDuotone().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
