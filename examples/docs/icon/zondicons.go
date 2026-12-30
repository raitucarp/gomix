package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "zondicons",
		Title:     "Zondicons",
		Package:   "zi",
		Prefix:    "Zi",
		Summary:   "A small set of solid 20-pixel icons by Steve Schoger.",
		Upstream:  "Zondicons",
		Address:   "https://www.zondicons.com",
		Version:   "0.1.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: zondiconsExample,
	})
}

func zondiconsExample() IsComponent {
	return Div(
		ZiHome().Element().Style(W(6), H(6)),
		ZiSearch().Element().Style(W(6), H(6)),
		ZiStarFull().Element().Style(W(6), H(6)),
		ZiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
