package addon

import "time"

// Examples of the charts page that need a server to keep them up to date.
// They compile with the site, so the code the page quotes is code that
// builds, but no page renders them.

// VisitorsChanged is the event a stream sends each new visitors chart
// with.
const VisitorsChanged ServerEvent = "visitors-changed"

// visitorsChart is the chart of today's visitors, hour by hour. The route
// at /charts/visitors renders it alone, and the stream sends it.
func visitorsChart(visitors ...float64) IsComponent {
	return ChartLine(
		ChartLabels("09:00", "10:00", "11:00", "12:00", "13:00", "14:00"),
		ChartSeries("Visitors", visitors...),
	).Title("Visitors today").Smooth()
}

// polledVisitors asks the route for the chart every ten seconds and puts
// it in place of the last.
func polledVisitors() IsComponent {
	return LiveChart(visitorsChart(120, 180, 240, 210, 260, 300)).
		Poll("/charts/visitors", 10*time.Second).
		Label("Visitors today")
}

// streamedVisitors puts in place the chart each VisitorsChanged event of
// the stream sends.
func streamedVisitors() IsComponent {
	return LiveChart(visitorsChart(120, 180, 240, 210, 260, 300)).
		Stream("/charts/stream", VisitorsChanged).
		Label("Visitors today")
}
