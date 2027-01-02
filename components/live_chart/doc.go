// Package live_chart keeps a chart up to date: it polls a route that
// renders the chart, or listens to an event stream that sends it.
//
// It wraps any chart, such as one of the chart addon, and swaps the
// chart the server renders into its place: the chart addon draws every
// chart htmx swaps in, and its data table, which screen readers read,
// stays in step. A pause button, shown once the page's scripts run,
// stops the updates, so no one has to watch a chart that never stands
// still.
//
//	live_chart.Root(salesChart(today)).
//		Poll("/sales/chart", 10*time.Second).
//		Label("Sales today")
//
//	live_chart.Root(salesChart(today)).
//		Stream("/sales/stream", SalesChanged)
//
// The route renders the chart alone; the stream sends it as its event.
package live_chart

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
