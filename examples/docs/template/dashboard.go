package template

func init() {
	RegisterTemplate(TemplatePage{
		Slug:    "dashboard",
		Order:   3,
		Title:   "Dashboard",
		Summary: "Key numbers with their trend, a chart of the month and the latest orders in a table.",
		Render:  DashboardTemplate,
		Notes: []string{
			"StatisticGroup lines up the numbers; each up or down indicator is coloured and named for screen readers.",
			"The chart comes from the chart addon and takes the theme's colours, in light and dark mode.",
			"The table scrolls sideways on a phone instead of squeezing its columns.",
		},
	})
}

// DashboardTemplate is a dashboard page.
func DashboardTemplate() IsComponent {
	return Container(
		Stack(
			HStack(
				Stack(
					Heading(Text("Overview")).SizeExtraExtraLarge(),
					StyledText(Text("The last 30 days of your store.")).ToneMuted(),
				).Gap(1),
				Button(Icon(LuDownload()), Text("Export")).VariantOutline(),
			).JustifyBetween(),
			SimpleGrid(
				DashboardNumber("Revenue", "$48,210", "12%", true),
				DashboardNumber("Orders", "1,284", "8%", true),
				DashboardNumber("Visitors", "32,904", "3%", false),
				DashboardNumber("Conversion", "3.9%", "0.4%", true),
			).MinChildWidth(Rem(13)).Gap(4),
			Card(
				CardHeader(CardTitle(Text("Revenue by week"))),
				CardBody(
					ChartArea(
						ChartLabels("Week 1", "Week 2", "Week 3", "Week 4"),
						ChartSeries("This month", 9800, 12400, 11900, 14110).Hue(ChartHueViolet),
						ChartSeries("Last month", 8700, 10100, 10800, 11400).Hue(ChartHueGray).Dashed(),
					).Prefix("$").Smooth().Height(240),
				),
			).VariantOutline(),
			Card(
				CardHeader(CardTitle(Text("Latest orders"))),
				CardBody(
					Table(
						TableHeader(TableRow(
							TableColumnHeader(Text("Customer")),
							TableColumnHeader(Text("Status")),
							TableColumnHeader(Text("Total")).Numeric(),
						)),
						TableBody(
							DashboardOrder("Ada Lovelace", "Paid", "$320.00"),
							DashboardOrder("Grace Hopper", "Shipped", "$89.50"),
							DashboardOrder("Alan Turing", "Refunded", "$45.00"),
							DashboardOrder("Katherine Johnson", "Paid", "$1,204.00"),
						),
					).Interactive(),
				),
			).VariantOutline(),
		).Gap(8),
	).Component().Py(10)
}

// DashboardNumber is one key number with its change since last month.
func DashboardNumber(label string, value string, change string, up bool) IsComponent {
	indicator := StatisticDownIndicator(Text(change))
	if up {
		indicator = StatisticUpIndicator(Text(change))
	}
	return Card(
		CardBody(
			Statistic(
				StatisticLabel(Text(label)),
				StatisticValueText(Text(value)),
				StatisticHelpText(indicator, Text(" since last month")),
			),
		),
	).VariantOutline()
}

// DashboardOrder is one row of the orders table.
func DashboardOrder(customer string, status string, total string) *TableRowComponent {
	palette := PaletteGreen
	switch status {
	case "Shipped":
		palette = PaletteBlue
	case "Refunded":
		palette = PaletteOrange
	}
	return TableRow(
		TableCell(HStack(Avatar(customer).SizeExtraSmall(), Text(customer))),
		TableCell(Badge(Text(status)).Palette(palette)),
		TableCell(Text(total)).Numeric(),
	)
}
