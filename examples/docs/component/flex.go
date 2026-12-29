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
	return Flex(layoutTile("Inbox"), layoutTile("Drafts"), layoutTile("Sent")).Gap(4)
}

func flexDirection() IsComponent {
	return Flex(layoutTile("Step one"), layoutTile("Step two"), layoutTile("Step three")).DirectionColumn().Gap(2)
}

func flexAlign() IsComponent {
	return Stack(
		Flex(layoutTile("Start"), layoutTile("Taller tile").Style(Py(8))).AlignStart().Gap(2),
		Flex(layoutTile("Center"), layoutTile("Taller tile").Style(Py(8))).AlignCenter().Gap(2),
		Flex(layoutTile("End"), layoutTile("Taller tile").Style(Py(8))).AlignEnd().Gap(2),
	).Gap(4)
}

func flexJustify() IsComponent {
	return Stack(
		Flex(layoutTile("Start"), layoutTile("Two")).JustifyStart().Gap(2),
		Flex(layoutTile("Center"), layoutTile("Two")).JustifyCenter().Gap(2),
		Flex(layoutTile("End"), layoutTile("Two")).JustifyEnd().Gap(2),
		Flex(layoutTile("Between"), layoutTile("Two")).JustifyBetween(),
		Flex(layoutTile("Around"), layoutTile("Two")).JustifyAround(),
		Flex(layoutTile("Evenly"), layoutTile("Two")).JustifyEvenly(),
	).Gap(3)
}

func flexWrap() IsComponent {
	return Flex(
		layoutTile("Monday"), layoutTile("Tuesday"), layoutTile("Wednesday"), layoutTile("Thursday"),
		layoutTile("Friday"), layoutTile("Saturday"), layoutTile("Sunday"),
	).Wrap().Gap(2)
}

func flexSpacer() IsComponent {
	return Flex(
		layoutTile("gomix"),
		layoutTile("Docs"),
		layoutTile("Sign in").Style(MsAuto()),
	).AlignCenter().Gap(2)
}
