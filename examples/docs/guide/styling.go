package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   1,
		Slug:    "styling",
		Title:   "Styling with utilities",
		Summary: "Style elements with typed utility functions.",
		Content: styling,
	})
}

func styling() IsComponent {
	return Content(
		Headline("Styling with utilities"),
		Lead("Each style function is one CSS declaration; gomix collects the ones a page uses into scoped CSS."),
		Paragraph("Utilities follow Tailwind's names in CamelCase. Variants such as Hover, Md or Dark wrap the utilities they apply to."),
		Example("A card", utilityCard),
		Example("A responsive row", responsiveRow),
	)
}

func utilityCard() IsComponent {
	return Div(
		H3(Text("Utility styles")).Element().Style(TextLg(), FontSemibold()),
		P(Text("Each style function becomes one CSS declaration.")).Element().Style(TextSm(), TextColor(TokenFgMuted)),
	).Element().Style(
		Px(6), Py(4), RoundedLg(),
		BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder),
		Hover(BorderColor(TokenBorderEmphasized)),
	)
}

func responsiveRow() IsComponent {
	box := func(label string) IsElement {
		return Div(Text(label)).Element().Style(Px(4), Py(3), BgColor(TokenBgMuted), RoundedMd())
	}
	return Div(box("One"), box("Two"), box("Three")).Element().Style(
		CssGrid(), Gap(3),
		Md(GridCols(3)),
	)
}
