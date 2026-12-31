package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "radix-icons",
		Title:     "Radix Icons",
		Package:   "rx",
		Prefix:    "Rx",
		Summary:   "Crisp 15-pixel icons from the Radix team, made for dense interfaces.",
		Upstream:  "Radix Icons",
		Address:   "https://www.radix-ui.com/icons",
		Version:   "default branch",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
			"Needs review: 15 icons of this module (align-center, align-end, align-horizontal-centers, align-start, align-stretch, align-vertical-centers, dot-solid, drawing-pin-solid, inner-shadow, justify-center, justify-end, justify-start, justify-stretch, outer-shadow and sewing-pin-solid) were not found upstream, so their source and licence are not verified.",
		},
		Example: radixIconsExample,
	})
}

func radixIconsExample() IsComponent {
	return Div(
		RxHome().Element().Style(W(6), H(6)),
		RxGear().Element().Style(W(6), H(6)),
		RxStar().Element().Style(W(6), H(6)),
		RxHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
