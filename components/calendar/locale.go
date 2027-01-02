package calendar

import (
	"github.com/raitucarp/gomix/i18n"
	"strings"
	"time"
)

// Locale names the months and weekdays a calendar shows, and the day its
// weeks start on. Weekdays count from Sunday, as in Go's time package.
type Locale struct {
	// Months are the month names, January first, as a month's title
	// writes them.
	Months [12]string
	// MonthsInDates are the month names as a full date writes them, where
	// a language writes them otherwise, such as марта in Russian; Months
	// when empty.
	MonthsInDates [12]string
	// Weekdays are the weekday names, Sunday first, read out by assistive
	// technology.
	Weekdays [7]string
	// ShortWeekdays head the grid's columns, Sunday first.
	ShortWeekdays [7]string
	// FirstDayOfWeek is the day each week row starts on.
	FirstDayOfWeek time.Weekday
	// MonthPattern writes a month's title from {month} and {year};
	// "{month} {year}" when empty.
	MonthPattern string
	// DayPattern writes a day's accessible name from {weekday}, {day},
	// {month} and {year}; "{weekday}, {day} {month} {year}" when empty.
	DayPattern string
	// Digits write the days and years, zero first, where the language's
	// default numbering system, as the Unicode CLDR has it, is not Latin:
	// ০১২৩৪৫৬৭৮৯ in Bengali. 0123456789 when empty.
	Digits string
}

// The placeholders of a locale's patterns.
const (
	weekdayPlaceholder = "{weekday}"
	dayPlaceholder     = "{day}"
	monthPlaceholder   = "{month}"
	yearPlaceholder    = "{year}"
)

// The patterns of a locale that sets none.
const (
	defaultMonthPattern = monthPlaceholder + " " + yearPlaceholder
	defaultDayPattern   = weekdayPlaceholder + ", " + dayPlaceholder + " " + monthPlaceholder + " " + yearPlaceholder
)

// English names the months and weekdays with Go's time package, and starts
// weeks on Sunday.
var English = englishLocale()

func englishLocale() Locale {
	var locale Locale
	for month := range 12 {
		locale.Months[month] = time.Month(month + 1).String()
	}
	for day := range 7 {
		name := time.Weekday(day).String()
		locale.Weekdays[day] = name
		locale.ShortWeekdays[day] = name[:2]
	}
	return locale
}

// The locales of some of the languages gomix speaks, as the Unicode CLDR
// writes them; ForLanguage gives the others.
var (
	// Indonesian names the months and weekdays in Indonesian, and starts
	// weeks on Sunday.
	Indonesian = ForLanguage(i18n.Indonesian)
	// German names the months and weekdays in German, and starts weeks on
	// Monday.
	German = ForLanguage(i18n.German)
	// French names the months and weekdays in French, and starts weeks on
	// Monday.
	French = ForLanguage(i18n.French)
	// Spanish names the months and weekdays in Spanish, and starts weeks on
	// Monday.
	Spanish = ForLanguage(i18n.Spanish)
	// Japanese names the months and weekdays in Japanese, titles a month
	// 2026年3月, and starts weeks on Sunday.
	Japanese = ForLanguage(i18n.Japanese)
)

// label is a day's accessible name, such as "Thursday, 5 March 2026".
func (locale Locale) label(day time.Time) string {
	return strings.NewReplacer(
		weekdayPlaceholder, locale.Weekdays[day.Weekday()],
		dayPlaceholder, locale.decimal(day.Day()),
		monthPlaceholder, locale.datesMonths()[day.Month()-1],
		yearPlaceholder, locale.decimal(day.Year()),
	).Replace(locale.dayPattern())
}

// heading is a month's title, such as "March 2026".
func (locale Locale) heading(month time.Time) string {
	return strings.NewReplacer(
		monthPlaceholder, locale.Months[month.Month()-1],
		yearPlaceholder, locale.decimal(month.Year()),
	).Replace(locale.monthPattern())
}

// datesMonths are the month names a full date writes.
func (locale Locale) datesMonths() [12]string {
	if locale.MonthsInDates[0] == "" {
		return locale.Months
	}
	return locale.MonthsInDates
}

// monthPattern is the pattern of a month's title.
func (locale Locale) monthPattern() string {
	if locale.MonthPattern == "" {
		return defaultMonthPattern
	}
	return locale.MonthPattern
}

// dayPattern is the pattern of a day's accessible name.
func (locale Locale) dayPattern() string {
	if locale.DayPattern == "" {
		return defaultDayPattern
	}
	return locale.DayPattern
}
