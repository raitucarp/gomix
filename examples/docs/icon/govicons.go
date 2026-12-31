package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "govicons",
		Title:     "Gov Icons",
		Package:   "gvi",
		Prefix:    "Gvi",
		Summary:   "Icons for government and civic subjects, by 540.",
		Upstream:  "Gov Icons by 540",
		Address:   "https://github.com/540co/govicons",
		Version:   "1.6.0",
		Licence:   "OFL-1.1",
		Attribution: []string{
			"SIL Open Font License 1.1: keep the licence text with the files, and do not sell the icons on their own.",
			"Upstream gives no copyright line; icons/govicons/NOTICE records this.",
		},
		Example: goviconsExample,
	})
}

func goviconsExample() IsComponent {
	return Div(
		GviSearch().Element().Style(W(6), H(6)),
		GviUser().Element().Style(W(6), H(6)),
		GviLibertyBell().Element().Style(W(6), H(6)),
		GviWhiteHouse().Element().Style(W(8), H(8), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
