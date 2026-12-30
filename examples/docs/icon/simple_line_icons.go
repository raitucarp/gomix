package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "simple-line-icons",
		Title:     "Simple Line Icons",
		Package:   "sl",
		Prefix:    "Sl",
		Summary:   "A small set of thin line icons.",
		Upstream:  "Simple Line Icons",
		Address:   "https://github.com/thesabbir/simple-line-icons",
		Version:   "2.5.5",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: simpleLineIconsExample,
	})
}

func simpleLineIconsExample() IsComponent {
	return Div(
		SlHome().Element().Style(W(6), H(6)),
		SlSettings().Element().Style(W(6), H(6)),
		SlStar().Element().Style(W(6), H(6)),
		SlHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
