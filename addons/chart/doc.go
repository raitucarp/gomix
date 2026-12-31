// Package chart draws charts with Chart.js: lines, areas, bars, pies,
// doughnuts, radars, polar areas and scatter plots.
//
// Describe a chart in Go, its labels and series, and install the addon.
// Only pages that hold a chart load Chart.js. Series take their colours
// from the theme's palette and redraw when the reader switches between
// light and dark. Every chart carries its data as a table too: screen
// readers read it, and it shows in place of the chart without JavaScript.
//
//	Web(
//		ChartAddon(),
//		PageAt("/", Page(
//			ChartBar(
//				ChartLabels("Mon", "Tue", "Wed", "Thu", "Fri"),
//				ChartSeries("Orders", 12, 19, 7, 15, 22).HueCyan(),
//				ChartSeries("Returns", 2, 3, 1, 4, 2).HuePink(),
//			).Title("Orders this week").Stacked(),
//		)),
//	)
//
// Charts that htmx swaps into a page are drawn when they arrive.
package chart

//gomix:alias Chart

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
