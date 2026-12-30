package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "iconpark",
		Title:     "IconPark",
		Package:   "icp",
		Prefix:    "Icp",
		Summary:   "ByteDance's library of more than two thousand outline icons.",
		Upstream:  "IconPark by ByteDance",
		Address:   "https://github.com/bytedance/IconPark",
		Version:   "default branch",
		Licence:   "Apache-2.0",
		Attribution: []string{
			"Apache-2.0: keep the licence text, and any notice, with copies of the files, and mark the files you change; no visible credit is required.",
			"The licence carries the copyright of Bytedance Inc.",
		},
		Example: iconparkExample,
	})
}

func iconparkExample() IsComponent {
	return Div(
		IcpHome().Element().Style(W(6), H(6)),
		IcpSearch().Element().Style(W(6), H(6)),
		IcpCalendar().Element().Style(W(6), H(6)),
		IcpLike().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
