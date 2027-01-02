package main

import (
	"fmt"
	"strings"
)

// The names the generated code gives the date and time styles.
var (
	dateStyleExpressions = map[string]string{"full": "DateStyleFull", "long": "DateStyleLong", "medium": "DateStyleMedium", "short": "DateStyleShort"}
	timeStyleExpressions = map[string]string{"short": "TimeStyleShort", "medium": "TimeStyleMedium", "long": "TimeStyleLong"}
)

// writeCalendars writes calendar_languages.go: how each language writes
// Gregorian dates.
func writeCalendars(path string, calendars []languageCalendar) error {
	var code strings.Builder
	code.WriteString(generatedHeader)
	code.WriteString(`// languageCalendars are how the languages gomix speaks write dates,
// English first, as the Unicode CLDR writes a Gregorian calendar in each:
// the month and weekday names in every width, as a date writes them and
// as they stand alone, the day periods, the eras, the patterns of dates,
// times and of a date with a time in each style, and the digits of the
// language's default numbering system.
var languageCalendars = []languageCalendar{
`)
	for _, calendar := range calendars {
		fmt.Fprintf(&code, "{%s, calendar{\n", calendar.language.expression)
		writeMonths(&code, "months", calendar.months)
		writeMonths(&code, "standaloneMonths", calendar.standaloneMonths)
		writeWeekdays(&code, "weekdays", calendar.weekdays)
		writeWeekdays(&code, "standaloneWeekdays", calendar.standaloneWeekdays)
		fmt.Fprintf(&code, "dayPeriods: [2]string{%s},\n", list(calendar.dayPeriods[:]))
		if calendar.noon != "" {
			fmt.Fprintf(&code, "noon: %s,\n", quote(calendar.noon))
		}
		if len(calendar.flexibleDayPeriods) > 0 {
			code.WriteString("flexibleDayPeriods: []flexibleDayPeriod{\n")
			for _, period := range calendar.flexibleDayPeriods {
				fmt.Fprintf(&code, "{%s, %d, %d},\n", quote(period.name), period.from, period.before)
			}
			code.WriteString("},\n")
		}
		fmt.Fprintf(&code, "eras: eraNames{wide: [2]string{%s}, abbreviated: [2]string{%s}, narrow: [2]string{%s}},\n",
			list(calendar.eras.wide[:]), list(calendar.eras.abbreviated[:]), list(calendar.eras.narrow[:]))
		writeStyles(&code, "dates", "DateStyle", dateStyles, dateStyleExpressions, calendar.dates)
		writeStyles(&code, "times", "TimeStyle", timeStyles, timeStyleExpressions, calendar.times)
		writeStyles(&code, "joins", "DateStyle", dateStyles, dateStyleExpressions, calendar.joins)
		fmt.Fprintf(&code, "digits: %s,\n", quote(calendar.digits))
		code.WriteString("}},\n")
	}
	code.WriteString("}\n")
	return writeGo(path, code.String())
}

// writeMonths writes a field of month names in each width.
func writeMonths(code *strings.Builder, field string, names monthNames) {
	fmt.Fprintf(code, "%s: monthNames{\nwide: [12]string{%s},\nabbreviated: [12]string{%s},\nnarrow: [12]string{%s},\n},\n",
		field, list(names.wide[:]), list(names.abbreviated[:]), list(names.narrow[:]))
}

// writeWeekdays writes a field of weekday names in each width.
func writeWeekdays(code *strings.Builder, field string, names weekdayNames) {
	fmt.Fprintf(code, "%s: weekdayNames{\nwide: [7]string{%s},\nabbreviated: [7]string{%s},\nshort: [7]string{%s},\nnarrow: [7]string{%s},\n},\n",
		field, list(names.wide[:]), list(names.abbreviated[:]), list(names.short[:]), list(names.narrow[:]))
}

// writeStyles writes a field of patterns by style.
func writeStyles(code *strings.Builder, field string, styleType string, styles []string, expressions map[string]string, patterns map[string]string) {
	entries := make([]string, 0, len(styles))
	for _, style := range styles {
		if pattern, found := patterns[style]; found {
			entries = append(entries, expressions[style]+": "+quote(pattern))
		}
	}
	fmt.Fprintf(code, "%s: map[%s]string{%s},\n", field, styleType, strings.Join(entries, ", "))
}
