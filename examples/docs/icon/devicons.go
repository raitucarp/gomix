package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "devicons",
		Title:     "Devicons",
		Package:   "di",
		Prefix:    "Di",
		Summary:   "Logos of programming languages, tools and services, for pages about software.",
		Upstream:  "Devicons",
		Address:   "https://github.com/vorillaz/devicons",
		Version:   "1.8.0",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"Release 1.8.0 states the MIT licence in its README rather than in a licence file; icons/devicons/LICENSE reproduces that statement.",
			"The logos are trademarks of their owners: use them only to refer to those products.",
		},
		Example: deviconsExample,
	})
}

func deviconsExample() IsComponent {
	return Div(
		DiGithub().Element().Style(W(6), H(6)),
		DiDocker().Element().Style(W(6), H(6)),
		DiGo().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
