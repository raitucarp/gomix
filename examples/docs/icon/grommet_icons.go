package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "grommet-icons",
		Title:     "Grommet Icons",
		Package:   "gr",
		Prefix:    "Gr",
		Summary:   "The icons of HPE's Grommet design system, on a 24-pixel grid.",
		Upstream:  "Grommet Icons by Hewlett Packard Enterprise",
		Address:   "https://icons.grommet.io",
		Version:   "v4.14.0",
		Licence:   "Apache-2.0",
		Attribution: []string{
			"Apache-2.0: keep the licence text, and any notice, with copies of the files, and mark the files you change; no visible credit is required.",
			"icons/grommet-icons/NOTICE carries the copyright of Hewlett Packard Enterprise Development LP.",
		},
		Example: grommetIconsExample,
	})
}

func grommetIconsExample() IsComponent {
	return Div(
		GrHome().Element().Style(W(6), H(6)),
		GrSearch().Element().Style(W(6), H(6)),
		GrSettingsOption().Element().Style(W(6), H(6)),
		GrStar().Element().Style(W(8), H(8), TextColor(TokenInkWarning)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
