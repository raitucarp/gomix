package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "fluentui-system-icons",
		Title:     "Fluent UI System Icons",
		Package:   "fl",
		Prefix:    "Fl",
		Summary:   "Microsoft's Fluent design icons, in regular and filled (…Filled) forms at 24 pixels.",
		Upstream:  "Fluent UI System Icons by Microsoft",
		Address:   "https://github.com/microsoft/fluentui-system-icons",
		Version:   "default branch",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: fluentuiSystemIconsExample,
	})
}

func fluentuiSystemIconsExample() IsComponent {
	return Div(
		FlHome().Element().Style(W(6), H(6)),
		FlSearch().Element().Style(W(6), H(6)),
		FlSettings().Element().Style(W(6), H(6)),
		FlHeartFilled().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
