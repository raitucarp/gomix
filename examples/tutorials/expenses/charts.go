package expenses

// CategoryChart draws what each category came to as bars. The chart
// carries its numbers as a table too, which screen readers read and which
// shows in its place without script.
func CategoryChart(report Report) IsComponent {
	names := make([]string, len(categories))
	spent := make([]float64, len(categories))
	for index, category := range categories {
		names[index] = string(category)
		spent[index] = report.ByCategory[category].Euros()
	}
	return ChartBar(
		ChartLabels(names...),
		ChartSeries("Spent", spent...).HueTeal(),
	).Title("By category").Horizontal().Prefix("€").Height(240)
}

// DailyChart draws what each day of the month came to.
func DailyChart(report Report) IsComponent {
	spent := make([]float64, len(report.ByDay))
	for day, amount := range report.ByDay {
		spent[day] = amount.Euros()
	}
	return ChartBar(
		ChartLabels(dayLabels(report.Month.Days())...),
		ChartSeries("Spent", spent...).HueSky(),
	).Title("By day").Prefix("€").Height(240)
}
