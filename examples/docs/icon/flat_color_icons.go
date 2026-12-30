package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "flat-color-icons",
		Title:     "Flat Color Icons",
		Package:   "fc",
		Prefix:    "Fc",
		Summary:   "Multicoloured flat icons by Icons8, whose colours are part of the artwork.",
		Upstream:  "Flat Color Icons by Icons8",
		Address:   "https://github.com/icons8/flat-color-icons",
		Version:   "1.0.2",
		Licence:   "MIT OR LicenseRef-Good-Boy",
		Attribution: []string{
			"Upstream offers the MIT licence or the Good Boy License, but ships no MIT text or copyright line; icons/flat-color-icons/NOTICE records this.",
			"The colours are fixed: TextColor does not change them.",
		},
		Example: flatColorIconsExample,
	})
}

func flatColorIconsExample() IsComponent {
	return Div(
		FcHome().Element().Style(W(6), H(6)),
		FcSearch().Element().Style(W(6), H(6)),
		FcSettings().Element().Style(W(6), H(6)),
		FcCalendar().Element().Style(W(6), H(6)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
