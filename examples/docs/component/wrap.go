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
		wrapTag("Go"), wrapTag("HTML"), wrapTag("CSS"), wrapTag("Alpine.js"), wrapTag("htmx"),
		wrapTag("Static sites"), wrapTag("Server rendering"), wrapTag("Accessibility"),
	)
}

func wrapGap() IsComponent {
	return Wrap(wrapTag("Small"), wrapTag("Medium"), wrapTag("Large"), wrapTag("Extra large")).Gap(5)
}

func wrapJustify() IsComponent {
	return Wrap(wrapTag("Bread"), wrapTag("Cheese"), wrapTag("Olives"), wrapTag("Tomatoes"), wrapTag("Basil")).JustifyCenter()
}

func wrapRowAndColumnGap() IsComponent {
	return Wrap(
		wrapTag("January"), wrapTag("February"), wrapTag("March"), wrapTag("April"), wrapTag("May"), wrapTag("June"),
		wrapTag("July"), wrapTag("August"), wrapTag("September"), wrapTag("October"), wrapTag("November"), wrapTag("December"),
	).ColumnGap(6).RowGap(2)
}

// wrapTag is a small rounded label, for the wrap examples.
func wrapTag(label string) IsComponent {
	return Box(Text(label)).AsInline().Style(Px(3), Py(1), TextSm(), RoundedFull(), BgColor(TokenSurfaceTint))
}
