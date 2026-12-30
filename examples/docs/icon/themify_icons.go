package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "themify-icons",
		Title:     "Themify Icons",
		Package:   "tfi",
		Prefix:    "Tfi",
		Summary:   "Line icons from Themify, inspired by Apple's design language.",
		Upstream:  "Themify Icons",
		Address:   "https://themify.me/themify-icons",
		Version:   "default branch",
		Licence:   "OFL-1.1 for the font; none stated for the SVG files",
		Attribution: []string{
			"Needs review: upstream licenses its font under OFL 1.1 and its code under MIT, but states no licence for the SVG files; see icons/themify-icons/NOTICE.",
		},
		Example: themifyIconsExample,
	})
}

func themifyIconsExample() IsComponent {
	return Div(
		TfiHome().Element().Style(W(6), H(6)),
		TfiSearch().Element().Style(W(6), H(6)),
		TfiSettings().Element().Style(W(6), H(6)),
		TfiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
