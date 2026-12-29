// Package stat renders a statistic: a label, a value and, optionally, a
// trend and help text. It is Chakra UI's Stat.
//
// A stat is a description list: the label is its term and the value and
// help text describe it. Value formats a number on the server, as a plain
// number, a currency amount, a percentage or a compact figure (1.2K).
// UpIndicator and DownIndicator mark a trend, with the direction spelled
// out for assistive technology.
//
//	Stat(
//		StatLabel(Text("Revenue")),
//		StatValue(93540.5).Currency("USD"),
//		StatHelpText(StatUpIndicator(), Text("12% since last month")),
//	)
package stat

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
