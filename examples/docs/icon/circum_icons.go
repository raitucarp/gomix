package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "circum-icons",
		Title:     "Circum Icons",
		Package:   "ci",
		Prefix:    "Ci",
		Summary:   "Light, rounded outline icons on a 24-pixel grid.",
		Upstream:  "Circum Icons",
		Address:   "https://github.com/Klarr-Agency/Circum-Icons",
		Version:   "about v2.0.0",
		Licence:   "MPL-2.0",
		Attribution: []string{
			"MPL-2.0 is a file-level copyleft: if you change one of these SVG files and distribute it, the changed file stays under MPL-2.0 and its source must be available. Using the icons unchanged asks only that you keep the licence text with them.",
		},
		Example: circumIconsExample,
	})
}

func circumIconsExample() IsComponent {
	return Div(
		CiHome().Element().Style(W(6), H(6)),
		CiSearch().Element().Style(W(6), H(6)),
		CiSettings().Element().Style(W(6), H(6)),
		CiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
