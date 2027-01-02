package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   7,
		Slug:    "charts",
		Title:   "Charts",
		Summary: "Line, area, bar, pie, radar and scatter charts with Chart.js, coloured by the theme.",
		Icon:    AddonIcon("charts"),
		Content: chartsPage,
	})
}

func chartsPage() IsComponent {
	return Content(
		Headline("Charts"),
		Lead("Describe a chart in Go, its labels and its series, and the chart addon draws it with Chart.js, in the theme's colours, in light and dark mode."),
		Subheading("Install"),
		CodeListing(chartInstallSnippet),
		Paragraph("Only pages that hold a chart load Chart.js. Each chart also carries its data as a table: screen readers read it, and it shows in place of the chart when JavaScript is off."),

		Subheading("Lines and areas"),
		Paragraph("ChartLine draws each series as a line through its values; Smooth curves it. ChartArea fills the area under each line, and Stacked rests the areas on one another."),
		Example("Lines", chartLines),
		Example("Stacked areas", chartAreas),

		Subheading("Bars"),
		Paragraph("ChartBar draws a set of bars for each series. Stacked piles them up; Horizontal lays them along."),
		Example("Stacked bars", chartStackedBars),
		Example("Horizontal bars", chartHorizontalBars),

		Subheading("Pies, doughnuts and polar areas"),
		Paragraph("These draw the first series, a slice for each label, coloured in turn from the palette."),
		Example("Doughnut", chartDoughnut),
		Example("Polar area", chartPolarArea),

		Subheading("Radar and scatter"),
		Example("Radar", chartRadar),
		Paragraph("ChartScatter plots points made with ChartAt, in series made with ChartPoints."),
		Example("Scatter", chartScatter),

		Subheading("Live updates"),
		Paragraph("LiveChart keeps a chart up to date from the server. It wraps the chart's first state, and puts each chart the server renders in its place: the addon draws every chart htmx swaps in, and the chart's data table stays in step. Poll asks a route for the chart at an interval; the route renders the chart alone."),
		CodeListing(SourceExcerpt(addonQuotedSources, "chart_live_examples.go", "visitorsChart")),
		CodeListing(SourceExcerpt(addonQuotedSources, "chart_live_examples.go", "polledVisitors")),
		Paragraph("Stream listens to a server-sent event stream instead, and puts in place the chart each event of the named ServerEvent sends."),
		CodeListing(SourceExcerpt(addonQuotedSources, "chart_live_examples.go", "streamedVisitors")),
		Paragraph("Once the page's scripts run, a pause button stops the updates, so no one has to watch a chart that never stands still. Label names the chart's region. Poll needs htmx on the page, from HtmxAddon, and Stream its hx-sse extension too, from HtmxExtensionAddon. Both need a server to answer, so this site shows them as code."),

		Subheading("Colours"),
		Paragraph("A series takes a hue of the theme's palette, by default in turn from cyan. HueCyan, HueViolet, HuePink, HueAmber, HueGrass and the rest choose one. Charts read the hue's light or dark scale for the reader's colour scheme and redraw when it changes; try the theme toggle in the header."),

		Subheading("Every option"),
		DataTable(
			[]string{"Option", "What it does"},
			[]string{".Title(text)", "A title above the chart."},
			[]string{".Stacked()", "Stacks series on one another."},
			[]string{".Horizontal()", "Lays bars along instead of up."},
			[]string{".Smooth()", "Curves lines between points."},
			[]string{".Legend(position)", "LegendTop, LegendBottom, LegendStart, LegendEnd or LegendHidden."},
			[]string{".Prefix(text), .Suffix(text)", "Text around every value, such as \"$\" or \" ms\"."},
			[]string{".Range(minimum, maximum)", "Fixes the value axis."},
			[]string{".Height(pixels)", "The chart's height; 320 unless set."},
			[]string{".Label(text)", "A description for screen readers."},
			[]string{"ChartSeries(name, values...).Hue(hue).Dashed()", "A series, its colour, and a dashed line."},
		),
	)
}
