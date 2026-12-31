package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "heroicons",
		Title:     "Heroicons",
		Package:   "hi",
		Prefix:    "Hi",
		Summary:   "The Tailwind CSS team's icons: 24-pixel outline (HiOutline…) and solid (Hi…) forms.",
		Upstream:  "Heroicons",
		Address:   "https://heroicons.com",
		Version:   "v2.2.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: heroiconsExample,
	})
}

func heroiconsExample() IsComponent {
	return Div(
		HiOutlineHome().Element().Style(W(6), H(6)),
		HiOutlineMagnifyingGlass().Element().Style(W(6), H(6)),
		HiOutlineCog6Tooth().Element().Style(W(6), H(6)),
		HiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
