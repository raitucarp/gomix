package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "css.gg",
		Title:     "css.gg",
		Package:   "cg",
		Prefix:    "Cg",
		Summary:   "Minimal geometric icons, first drawn in pure CSS, here as SVG on a 24-pixel grid.",
		Upstream:  "css.gg",
		Address:   "https://css.gg",
		Version:   "2.1.1",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"The files are from release 2.1.1, which upstream published under MIT; icons/css.gg/NOTICE explains the licence of later releases.",
		},
		Example: cssGgExample,
	})
}

func cssGgExample() IsComponent {
	return Div(
		CgHome().Element().Style(W(6), H(6)),
		CgSearch().Element().Style(W(6), H(6)),
		CgOptions().Element().Style(W(6), H(6)),
		CgHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
