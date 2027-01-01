package expenses

import "strconv"

// Statistics are the month's figures at a glance. The values are numbers,
// formatted on the server: Currency writes the total in euros.
func Statistics(report Report) IsComponent {
	largest := "Nothing yet"
	if report.Largest != "" {
		largest = string(report.Largest)
	}
	return StatisticGroup(
		Statistic(StatisticLabel(Text("Spent")), StatisticValue(report.Total.Euros()).Currency(euro)),
		Statistic(StatisticLabel(Text("Expenses")), StatisticValue(float64(report.Count))),
		Statistic(StatisticLabel(Text("Most on")), StatisticValueText(Text(largest))),
	)
}

// dayLabels name the days of a month for a chart's axis: 1, 2, 3 and on.
func dayLabels(days int) []string {
	labels := make([]string, days)
	for day := range labels {
		labels[day] = strconv.Itoa(day + 1)
	}
	return labels
}
