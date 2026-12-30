package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "bootstrap-icons",
		Title:     "Bootstrap Icons",
		Package:   "bs",
		Prefix:    "Bs",
		Summary:   "Over two thousand icons from the Bootstrap project on a 16-pixel grid, most in outline and filled (…Fill) forms.",
		Upstream:  "Bootstrap Icons",
		Address:   "https://icons.getbootstrap.com",
		Version:   "v1.13.1",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: bootstrapIconsExample,
	})
}

func bootstrapIconsExample() IsComponent {
	return Div(
		BsHouse().Element().Style(W(6), H(6)),
		BsSearch().Element().Style(W(6), H(6)),
		BsGear().Element().Style(W(6), H(6)),
		BsHeartFill().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
