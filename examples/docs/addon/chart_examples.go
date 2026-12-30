package addon

func chartLines() IsComponent {
	return ChartLine(
		ChartLabels("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul"),
		ChartSeries("Visitors", 1200, 1900, 1700, 2600, 3100, 2900, 3800),
		ChartSeries("Sign-ups", 300, 420, 380, 610, 720, 690, 940).HueViolet(),
		ChartSeries("Target", 1500, 1800, 2100, 2400, 2700, 3000, 3300).HueGray().Dashed(),
	).Title("Traffic this year").Smooth()
}

func chartAreas() IsComponent {
	return ChartArea(
		ChartLabels("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"),
		ChartSeries("Desktop", 42, 51, 48, 57, 61, 30, 25).HueIris(),
		ChartSeries("Mobile", 30, 35, 41, 38, 46, 52, 49).HuePink(),
		ChartSeries("Tablet", 8, 9, 7, 11, 12, 14, 13).HueTeal(),
	).Title("Sessions by device").Stacked().Smooth().Suffix("k")
}

func chartStackedBars() IsComponent {
	return ChartBar(
		ChartLabels("Q1", "Q2", "Q3", "Q4"),
		ChartSeries("Subscriptions", 48, 56, 61, 74),
		ChartSeries("Services", 21, 24, 22, 30).HueAmber(),
		ChartSeries("Hardware", 12, 9, 14, 18).HueGrass(),
	).Title("Revenue by quarter").Stacked().Prefix("$").Suffix("k")
}

func chartHorizontalBars() IsComponent {
	return ChartBar(
		ChartLabels("Go", "Rust", "TypeScript", "Python", "Zig"),
		ChartSeries("Satisfaction", 92, 87, 73, 68, 81).HueCyan(),
	).Title("Would use again").Horizontal().Suffix("%").Range(0, 100).Height(260)
}

func chartDoughnut() IsComponent {
	return ChartDoughnut(
		ChartLabels("Components", "Styles", "Elements", "Addons", "Icons"),
		ChartSeries("Files", 340, 210, 120, 64, 39),
	).Title("Where the code lives").LegendEnd()
}

func chartPolarArea() IsComponent {
	return ChartPolarArea(
		ChartLabels("Speed", "Safety", "Simplicity", "Tooling", "Community"),
		ChartSeries("Score", 9, 8, 10, 7, 8),
	).Title("Why teams pick Go").LegendBottom()
}

func chartRadar() IsComponent {
	return ChartRadar(
		ChartLabels("Markup", "Styling", "Interactivity", "Theming", "Static output", "Typing"),
		ChartSeries("gomix", 9, 9, 7, 9, 10, 10),
		ChartSeries("Templates", 6, 5, 4, 5, 7, 3).HuePink(),
	).Title("Building pages two ways").Range(0, 10)
}

func chartScatter() IsComponent {
	return ChartScatter(
		ChartPoints("Small pages", ChartAt(12, 40), ChartAt(18, 52), ChartAt(25, 61), ChartAt(31, 70), ChartAt(36, 74)),
		ChartPoints("Large pages", ChartAt(48, 95), ChartAt(55, 118), ChartAt(63, 130), ChartAt(71, 151), ChartAt(80, 166)).HueAmber(),
	).Title("Render time against components").Suffix(" ms")
}
