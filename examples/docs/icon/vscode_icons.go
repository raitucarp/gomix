package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "vscode-icons",
		Title:     "Codicons",
		Package:   "vsc",
		Prefix:    "Vsc",
		Summary:   "The icons of Visual Studio Code's interface, Microsoft's Codicons (not the file icons of the vscode-icons extension).",
		Upstream:  "Codicons by Microsoft",
		Address:   "https://github.com/microsoft/vscode-codicons",
		Version:   "v0.0.41",
		Licence:   "CC-BY-4.0",
		Attribution: []string{
			"CC BY 4.0: credit Microsoft's Codicons visibly, for example on your app's credits page; see icons/vscode-icons/NOTICE.",
		},
		Example: vscodeIconsExample,
	})
}

func vscodeIconsExample() IsComponent {
	return Div(
		VscHome().Element().Style(W(6), H(6)),
		VscSearch().Element().Style(W(6), H(6)),
		VscSettingsGear().Element().Style(W(6), H(6)),
		VscHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
