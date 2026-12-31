// Package statistic renders a statistic: a label, a value and, optionally, a
// trend and help text.
//
// A statistic is a description list: the label is its term and the value and
// help text describe it. Value formats a number on the server, as a plain
// number, a currency amount, a percentage or a compact figure (1.2K).
// UpIndicator and DownIndicator mark a trend, with the direction spelled
// out for assistive technology.
//
//	Statistic(
//		StatisticLabel(Text("Revenue")),
//		StatisticValue(93540.5).Currency("USD"),
//		StatisticHelpText(StatisticUpIndicator(), Text("12% since last month")),
//	)
package statistic

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
