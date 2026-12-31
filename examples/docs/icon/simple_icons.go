package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "simple-icons",
		Title:     "Simple Icons",
		Package:   "si",
		Prefix:    "Si",
		Summary:   "Single-colour SVG logos of more than three thousand brands.",
		Upstream:  "Simple Icons",
		Address:   "https://simpleicons.org",
		Version:   "15.16.1",
		Licence:   "CC0-1.0",
		Attribution: []string{
			"CC0 covers the SVG files only: the brands shown are trademarks of their owners, and using a logo can still need its owner's permission; see icons/simple-icons/NOTICE.",
		},
		Example: simpleIconsExample,
	})
}

func simpleIconsExample() IsComponent {
	return Div(
		SiGithub().Element().Style(W(6), H(6)),
		SiDocker().Element().Style(W(6), H(6)),
		SiGooglecloud().Element().Style(W(6), H(6)),
		SiGo().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
