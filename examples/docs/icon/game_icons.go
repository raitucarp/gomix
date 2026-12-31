package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "game-icons",
		Title:     "Game-icons.net",
		Package:   "gi",
		Prefix:    "Gi",
		Summary:   "Over four thousand icons for games, drawn by many artists: weapons, creatures, magic, items, places and more.",
		Upstream:  "Game-icons.net",
		Address:   "https://game-icons.net",
		Version:   "commit b659ba7 (2025-05-04)",
		Licence:   "CC-BY-3.0, with some icons CC0-1.0",
		Attribution: []string{
			"Most icons are CC BY 3.0: credit the author of each icon you show, visibly; icons/game-icons/NOTICE lists the author of every icon. The icons by Viscious Speed and Zeromancer are CC0 and need no credit.",
			"The files differ from upstream (background removed, colour following the text): say that they were modified when you credit them.",
		},
		Example: gameIconsExample,
	})
}

func gameIconsExample() IsComponent {
	return Div(
		GiDragonHead().Element().Style(W(6), H(6)),
		GiCrossedSwords().Element().Style(W(6), H(6)),
		GiCastle().Element().Style(W(6), H(6)),
		GiTreasureMap().Element().Style(W(8), H(8), TextColor(TokenInkWarning)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
