package component

func init() {
	Register(ComponentPage{
		Name:        "Stat",
		Summary:     "A figure with its label, and how it has changed.",
		AlsoKnownAs: []string{"Statistic", "Metric", "KPI"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicStat),
			Demonstrate("Formatted values", statFormats),
			Demonstrate("Unit", statWithUnit),
			Demonstrate("Trend", statTrends),
			Demonstrate("Sizes", statSizes),
			Demonstrate("Group", statGroup),
		},
		Parts: []AnatomyPart{
			Anatomy("Stat", "dl", "The figure and its label."),
			Anatomy("StatLabel", "dt", "What the figure measures."),
			Anatomy("StatValue", "dd", "The figure, written from a number in Go."),
			Anatomy("StatValueText", "dd", "A figure written by hand."),
			Anatomy("StatValueUnit", "span", "The unit after the figure."),
			Anatomy("StatHelpText", "dd", "A note under the figure, such as the period it covers."),
			Anatomy("StatUpIndicator, StatDownIndicator", "span", "An arrow and the size of a change."),
			Anatomy("StatGroup", "div", "A row of stats."),
		},
		Accessibility: []string{
			"A stat is a description list, so its label and figure are announced together.",
			"Trend arrows are hidden from assistive technology; the indicator says \"Increased by\" or \"Decreased by\" in words instead, which Label can change.",
			"A fall is not always bad: give a down indicator the green palette when less is better, such as for costs.",
		},
	})
}

func basicStat() IsComponent {
	return Stat(
		StatLabel(Text("Unique visitors")),
		StatValue(192100),
	)
}

func statFormats() IsComponent {
	return StatGroup(
		Stat(StatLabel(Text("Revenue")), StatValue(93540.5).Currency("USD")),
		Stat(StatLabel(Text("Conversion")), StatValue(0.0412).Percent().Decimals(1)),
		Stat(StatLabel(Text("Downloads")), StatValue(3400000).Compact()),
		Stat(StatLabel(Text("Sales")), StatValue(1250000).Currency("EUR").Compact()),
	)
}

func statWithUnit() IsComponent {
	return Stat(
		StatLabel(Text("Response time")),
		StatValue(184).Unit("ms"),
		StatHelpText(Text("Median over the last hour")),
	)
}

func statTrends() IsComponent {
	return StatGroup(
		Stat(
			StatLabel(Text("Revenue")),
			StatValue(93540.5).Currency("USD"),
			StatHelpText(StatUpIndicator(Text("12%")), Text(" since last month")),
		),
		Stat(
			StatLabel(Text("Refunds")),
			StatValue(1204).Currency("USD"),
			StatHelpText(StatDownIndicator(Text("8%")).PaletteGreen(), Text(" since last month")),
		),
		Stat(
			StatLabel(Text("Active users")),
			StatValue(8240),
			StatHelpText(StatDownIndicator(Text("3%")), Text(" since last week")),
		),
	)
}

func statSizes() IsComponent {
	return StatGroup(
		Stat(StatLabel(Text("Small")), StatValue(1024)).SizeSmall(),
		Stat(StatLabel(Text("Medium")), StatValue(1024)).SizeMedium(),
		Stat(StatLabel(Text("Large")), StatValue(1024)).SizeLarge(),
	)
}

func statGroup() IsComponent {
	return StatGroup(
		Stat(StatLabel(Text("Orders")), StatValue(1280)),
		Stat(StatLabel(Text("Average order")), StatValue(73.08).Currency("USD")),
		Stat(StatLabel(Text("Returning customers")), StatValue(0.38).Percent()),
	)
}
