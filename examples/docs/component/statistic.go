package component

func init() {
	Register(ComponentPage{
		Name:        "Statistic",
		Summary:     "A figure with its label, and how it has changed.",
		AlsoKnownAs: []string{"Stat", "Metric", "KPI"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicStatistic),
			Demonstrate("Formatted values", statisticFormats),
			Demonstrate("Unit", statisticWithUnit),
			Demonstrate("Trend", statisticTrends),
			Demonstrate("Sizes", statisticSizes),
			Demonstrate("Group", statisticGroup),
		},
		Parts: []AnatomyPart{
			Anatomy("Statistic", "dl", "The figure and its label."),
			Anatomy("StatisticLabel", "dt", "What the figure measures."),
			Anatomy("StatisticValue", "dd", "The figure, written from a number in Go."),
			Anatomy("StatisticValueText", "dd", "A figure written by hand."),
			Anatomy("StatisticValueUnit", "span", "The unit after the figure."),
			Anatomy("StatisticHelpText", "dd", "A note under the figure, such as the period it covers."),
			Anatomy("StatisticUpIndicator, StatisticDownIndicator", "span", "An arrow and the size of a change."),
			Anatomy("StatisticGroup", "div", "A row of statistics."),
		},
		Accessibility: []string{
			"A statistic is a description list, so its label and figure are announced together.",
			"Trend arrows are hidden from assistive technology; the indicator says \"Increased by\" or \"Decreased by\" in words instead, which Label can change.",
			"A fall is not always bad: give a down indicator the green palette when less is better, such as for costs.",
		},
	})
}

func basicStatistic() IsComponent {
	return Statistic(
		StatisticLabel(Text("Unique visitors")),
		StatisticValue(192100),
	)
}

func statisticFormats() IsComponent {
	return StatisticGroup(
		Statistic(StatisticLabel(Text("Revenue")), StatisticValue(93540.5).Currency("USD")),
		Statistic(StatisticLabel(Text("Conversion")), StatisticValue(0.0412).Percent().Decimals(1)),
		Statistic(StatisticLabel(Text("Downloads")), StatisticValue(3400000).Compact()),
		Statistic(StatisticLabel(Text("Sales")), StatisticValue(1250000).Currency("EUR").Compact()),
	)
}

func statisticWithUnit() IsComponent {
	return Statistic(
		StatisticLabel(Text("Response time")),
		StatisticValue(184).Unit("ms"),
		StatisticHelpText(Text("Median over the last hour")),
	)
}

func statisticTrends() IsComponent {
	return StatisticGroup(
		Statistic(
			StatisticLabel(Text("Revenue")),
			StatisticValue(93540.5).Currency("USD"),
			StatisticHelpText(StatisticUpIndicator(Text("12%")), Text(" since last month")),
		),
		Statistic(
			StatisticLabel(Text("Refunds")),
			StatisticValue(1204).Currency("USD"),
			StatisticHelpText(StatisticDownIndicator(Text("8%")).PaletteGreen(), Text(" since last month")),
		),
		Statistic(
			StatisticLabel(Text("Active users")),
			StatisticValue(8240),
			StatisticHelpText(StatisticDownIndicator(Text("3%")), Text(" since last week")),
		),
	)
}

func statisticSizes() IsComponent {
	return StatisticGroup(
		Statistic(StatisticLabel(Text("Small")), StatisticValue(1024)).SizeSmall(),
		Statistic(StatisticLabel(Text("Medium")), StatisticValue(1024)).SizeMedium(),
		Statistic(StatisticLabel(Text("Large")), StatisticValue(1024)).SizeLarge(),
	)
}

func statisticGroup() IsComponent {
	return StatisticGroup(
		Statistic(StatisticLabel(Text("Orders")), StatisticValue(1280)),
		Statistic(StatisticLabel(Text("Average order")), StatisticValue(73.08).Currency("USD")),
		Statistic(StatisticLabel(Text("Returning customers")), StatisticValue(0.38).Percent()),
	)
}
