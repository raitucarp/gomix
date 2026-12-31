package component

func init() {
	Register(ComponentPage{
		Name:        "Wrap",
		Summary:     "Children side by side with even gaps, moving onto a new line when the row is full.",
		AlsoKnownAs: []string{"Cluster", "Flex wrap"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicWrap),
			Demonstrate("Gap", wrapGap),
			Demonstrate("Justify", wrapJustify),
			Demonstrate("Row and column gaps", wrapRowAndColumnGap),
		},
		Parts: []AnatomyPart{
			Anatomy("Wrap", "div", "Lays its children out in rows that wrap."),
			Anatomy("WrapItem", "div", "Optional child that lines up its own content at the top."),
		},
		Accessibility: []string{
			"Wrap changes only where children appear; reading and Tab order follow the source.",
		},
	})
}

func basicWrap() IsComponent {
	return Wrap(
		WrapRoundedLabel("Go"), WrapRoundedLabel("HTML"), WrapRoundedLabel("CSS"), WrapRoundedLabel("Alpine.js"), WrapRoundedLabel("htmx"),
		WrapRoundedLabel("Static sites"), WrapRoundedLabel("Server rendering"), WrapRoundedLabel("Accessibility"),
	)
}

func wrapGap() IsComponent {
	return Wrap(WrapRoundedLabel("Small"), WrapRoundedLabel("Medium"), WrapRoundedLabel("Large"), WrapRoundedLabel("Extra large")).Gap(5)
}

func wrapJustify() IsComponent {
	return Wrap(WrapRoundedLabel("Bread"), WrapRoundedLabel("Cheese"), WrapRoundedLabel("Olives"), WrapRoundedLabel("Tomatoes"), WrapRoundedLabel("Basil")).JustifyCenter()
}

func wrapRowAndColumnGap() IsComponent {
	return Wrap(
		WrapRoundedLabel("January"), WrapRoundedLabel("February"), WrapRoundedLabel("March"), WrapRoundedLabel("April"), WrapRoundedLabel("May"), WrapRoundedLabel("June"),
		WrapRoundedLabel("July"), WrapRoundedLabel("August"), WrapRoundedLabel("September"), WrapRoundedLabel("October"), WrapRoundedLabel("November"), WrapRoundedLabel("December"),
	).ColumnGap(6).RowGap(2)
}

// WrapRoundedLabel is a small rounded label, for the wrap examples.
func WrapRoundedLabel(label string) IsComponent {
	return Box(Text(label)).AsInline().Style(Px(3), Py(1), TextSm(), RoundedFull(), BgColor(TokenSurfaceTint))
}
