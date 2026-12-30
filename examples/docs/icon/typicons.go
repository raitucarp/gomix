package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "typicons",
		Title:     "Typicons",
		Package:   "ti",
		Prefix:    "Ti",
		Summary:   "Rounded icons by Stephen Hutchings, many in filled and outline (…Outline) forms.",
		Upstream:  "Typicons",
		Address:   "https://www.s-ings.com/typicons",
		Version:   "2.1.2",
		Licence:   "CC-BY-SA-4.0 for the artwork, OFL-1.1 for the font",
		Attribution: []string{
			"CC BY-SA 4.0: credit Typicons visibly, and share icons you change under the same licence; see icons/typicons/NOTICE.",
		},
		Example: typiconsExample,
	})
}

func typiconsExample() IsComponent {
	return Div(
		TiHome().Element().Style(W(6), H(6)),
		TiUser().Element().Style(W(6), H(6)),
		TiStar().Element().Style(W(6), H(6)),
		TiHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
