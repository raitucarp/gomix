package component

func init() {
	Register(ComponentPage{
		Name:        "SegmentedControl",
		Summary:     "A row of mutually exclusive options with a highlight that slides to the chosen one.",
		AlsoKnownAs: []string{"Segmented button", "Toggle button group", "Radio button group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSegmentedControl),
			Demonstrate("In a settings row", themeSegmentedControl),
			Demonstrate("Sizes", segmentedControlSizes),
			Demonstrate("Vertical", verticalSegmentedControl),
			Demonstrate("Disabled option", disabledSegmentedControlItem),
			Demonstrate("Disabled", disabledSegmentedControl),
		},
		Parts: []AnatomyPart{
			Anatomy("SegmentedControl", "div", "The radio group: the track the options sit on."),
			Anatomy("Indicator", "span", "The highlight under the chosen option; it slides when the choice changes."),
			Anatomy("SegmentedControlItem", "label", "One option: a visually hidden radio button and its text or icon."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the chosen option, or the first one."),
			Keystroke("Arrow Right, Arrow Down", "Chooses the next option."),
			Keystroke("Arrow Left, Arrow Up", "Chooses the previous option."),
		},
		Accessibility: []string{
			"The options are native radio buttons in one group: the browser gives the group one Tab stop and the arrow keys, and the choice submits with the form.",
			"Without JavaScript the chosen option is shaded by CSS; the script only animates the highlight.",
			"Label names the group, for example \"View\".",
		},
	})
}

func basicSegmentedControl() IsComponent {
	return SegmentedControl(
		SegmentedControlItem("day", Text("Day")),
		SegmentedControlItem("week", Text("Week")),
		SegmentedControlItem("month", Text("Month")),
		SegmentedControlItem("year", Text("Year")),
	).Name("range").Label("Range").DefaultValue("week")
}

func themeSegmentedControl() IsComponent {
	return HStack(
		StyledText(Text("Appearance")).AsSpan().SizeSm(),
		SegmentedControl(
			SegmentedControlItem("light", Text("Light")),
			SegmentedControlItem("dark", Text("Dark")),
			SegmentedControlItem("system", Text("System")),
		).Name("theme").Label("Appearance").DefaultValue("system").SizeSmall(),
	).JustifyBetween().Gap(4).Component().MaxWMd()
}

func segmentedControlSizes() IsComponent {
	return Stack(
		ViewSegmentedControl().SizeExtraSmall(),
		ViewSegmentedControl().SizeSmall(),
		ViewSegmentedControl().SizeMedium(),
		ViewSegmentedControl().SizeLarge(),
	).AlignStart().Gap(4)
}

func verticalSegmentedControl() IsComponent {
	return ViewSegmentedControl().OrientationVertical()
}

func disabledSegmentedControlItem() IsComponent {
	return SegmentedControl(
		SegmentedControlItem("standard", Text("Standard")),
		SegmentedControlItem("express", Text("Express")),
		SegmentedControlItem("same-day", Text("Same day")).Disabled(),
	).Name("delivery").Label("Delivery").DefaultValue("standard")
}

func disabledSegmentedControl() IsComponent {
	return ViewSegmentedControl().Disabled()
}

// ViewSegmentedControl is the segmented control the examples above
// restyle.
func ViewSegmentedControl() *SegmentedControlRootComponent {
	return SegmentedControl(
		SegmentedControlItem("preview", Text("Preview")),
		SegmentedControlItem("code", Text("Code")),
		SegmentedControlItem("both", Text("Both")),
	).Label("Show").DefaultValue("preview")
}
