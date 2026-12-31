package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "icomoon-free",
		Title:     "IcoMoon Free",
		Package:   "im",
		Prefix:    "Im",
		Summary:   "The free IcoMoon set: compact solid icons on a 16-pixel grid.",
		Upstream:  "IcoMoon Free",
		Address:   "https://github.com/Keyamoon/IcoMoon-Free",
		Version:   "commit d85f38e",
		Licence:   "CC-BY-4.0",
		Attribution: []string{
			"Upstream offers CC BY 4.0 or the GPL; gomix redistributes the files under CC BY 4.0, so credit IcoMoon visibly, for example on your app's credits page.",
		},
		Example: icomoonFreeExample,
	})
}

func icomoonFreeExample() IsComponent {
	return Div(
		ImHome().Element().Style(W(6), H(6)),
		ImSearch().Element().Style(W(6), H(6)),
		ImHeart().Element().Style(W(6), H(6)),
		ImStarFull().Element().Style(W(8), H(8), TextColor(TokenInkWarning)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
