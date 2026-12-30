package component

func init() {
	Register(ComponentPage{
		Name:        "Flex",
		Summary:     "A flexbox row or column, with direction, alignment, justification, wrapping and gaps as options.",
		AlsoKnownAs: []string{"Flexbox", "Flex layout (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFlex),
			Demonstrate("Direction", flexDirection),
			Demonstrate("Align", flexAlign),
			Demonstrate("Justify", flexJustify),
			Demonstrate("Wrap", flexWrap),
			Demonstrate("Push to the end", flexSpacer),
		},
		Parts: []AnatomyPart{
			Anatomy("Flex", "div", "Lays its children out in a row or a column."),
		},
		Accessibility: []string{
			"Flex changes only the visual order with the reverse directions; screen readers and the Tab key follow the source order, so keep it meaningful.",
		},
	})
}

func basicFlex() IsComponent {
	return Flex(LayoutTile("Inbox"), LayoutTile("Drafts"), LayoutTile("Sent")).Gap(4)
}

func flexDirection() IsComponent {
	return Flex(LayoutTile("Step one"), LayoutTile("Step two"), LayoutTile("Step three")).DirectionColumn().Gap(2)
}

func flexAlign() IsComponent {
	return Stack(
		Flex(LayoutTile("Start"), LayoutTile("Taller tile").Style(Py(8))).AlignStart().Gap(2),
		Flex(LayoutTile("Center"), LayoutTile("Taller tile").Style(Py(8))).AlignCenter().Gap(2),
		Flex(LayoutTile("End"), LayoutTile("Taller tile").Style(Py(8))).AlignEnd().Gap(2),
	).Gap(4)
}

func flexJustify() IsComponent {
	return Stack(
		Flex(LayoutTile("Start"), LayoutTile("Two")).JustifyStart().Gap(2),
		Flex(LayoutTile("Center"), LayoutTile("Two")).JustifyCenter().Gap(2),
		Flex(LayoutTile("End"), LayoutTile("Two")).JustifyEnd().Gap(2),
		Flex(LayoutTile("Between"), LayoutTile("Two")).JustifyBetween(),
		Flex(LayoutTile("Around"), LayoutTile("Two")).JustifyAround(),
		Flex(LayoutTile("Evenly"), LayoutTile("Two")).JustifyEvenly(),
	).Gap(3)
}

func flexWrap() IsComponent {
	return Flex(
		LayoutTile("Monday"), LayoutTile("Tuesday"), LayoutTile("Wednesday"), LayoutTile("Thursday"),
		LayoutTile("Friday"), LayoutTile("Saturday"), LayoutTile("Sunday"),
	).Wrap().Gap(2)
}

func flexSpacer() IsComponent {
	return Flex(
		LayoutTile("gomix"),
		LayoutTile("Docs"),
		LayoutTile("Sign in").Style(MsAuto()),
	).AlignCenter().Gap(2)
}
