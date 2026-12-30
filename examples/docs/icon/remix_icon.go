package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "remix-icon",
		Title:     "Remix Icon",
		Package:   "ri",
		Prefix:    "Ri",
		Summary:   "Neutral-style icons in line (…Line) and fill (…Fill) forms on a 24-pixel grid.",
		Upstream:  "Remix Icon",
		Address:   "https://remixicon.com",
		Version:   "v4.7.0",
		Licence:   "Apache-2.0",
		Attribution: []string{
			"Apache-2.0: keep the licence text, and any notice, with copies of the files, and mark the files you change; no visible credit is required.",
			"Release v4.7.0 was published under Apache-2.0; icons/remix-icon/LICENSE is its licence.",
		},
		Example: remixIconExample,
	})
}

func remixIconExample() IsComponent {
	return Div(
		RiHomeLine().Element().Style(W(6), H(6)),
		RiSearchLine().Element().Style(W(6), H(6)),
		RiSettings3Line().Element().Style(W(6), H(6)),
		RiHeartFill().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
