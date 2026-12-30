package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "FormatDate",
		Summary:     "A date and time written for a locale, or as a time relative to now.",
		AlsoKnownAs: []string{"Date format", "Relative time", "Intl.DateTimeFormat"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFormatDate),
			Demonstrate("Date styles", formatDateStyles),
			Demonstrate("Time styles", formatDateTimeStyles),
			Demonstrate("Locales", formatDateLocales),
			Demonstrate("Time zones", formatDateTimeZones),
			Demonstrate("Relative time", formatDateRelative),
			Demonstrate("Relative time in numbers", formatDateNumeric),
			Demonstrate("Relative time in other locales", formatDateRelativeLocales),
			Demonstrate("Kept current in the browser", formatDateRefresh),
		},
		Parts: []AnatomyPart{
			Anatomy("FormatDate", "time", "The formatted date as text; its datetime attribute keeps the date or instant."),
		},
		Accessibility: []string{
			"The date is text rendered on the server, read like any other text.",
			"The time element's datetime attribute carries the machine-readable date for browsers, search engines and scripts.",
			"A relative time carries the full date and time as its title.",
		},
	})
}

// releaseDay is the moment the date examples write.
var releaseDay = time.Date(2026, time.December, 29, 15, 4, 0, 0, time.UTC)

func basicFormatDate() IsComponent {
	return FormatDate(releaseDay)
}

func formatDateStyles() IsComponent {
	return formatDateList(
		FormatDate(releaseDay).DateStyleFull(),
		FormatDate(releaseDay).DateStyleLong(),
		FormatDate(releaseDay).DateStyleMedium(),
		FormatDate(releaseDay).DateStyleShort(),
	)
}

func formatDateTimeStyles() IsComponent {
	return formatDateList(
		FormatDate(releaseDay).DateStyleNone().TimeStyleShort(),
		FormatDate(releaseDay).DateStyleNone().TimeStyleMedium(),
		FormatDate(releaseDay).DateStyleNone().TimeStyleLong(),
		FormatDate(releaseDay).DateStyleShort().TimeStyleShort(),
		FormatDate(releaseDay).DateStyleLong().TimeStyleShort(),
	)
}

func formatDateLocales() IsComponent {
	return formatDateList(
		FormatDate(releaseDay).DateStyleFull().LocaleBritishEnglish(),
		FormatDate(releaseDay).DateStyleFull().LocaleGerman(),
		FormatDate(releaseDay).DateStyleFull().LocaleFrench(),
		FormatDate(releaseDay).DateStyleFull().LocaleSpanish(),
		FormatDate(releaseDay).DateStyleFull().LocaleBrazilianPortuguese(),
		FormatDate(releaseDay).DateStyleFull().LocaleJapanese(),
		FormatDate(releaseDay).DateStyleFull().LocaleIndonesian(),
	)
}

func formatDateTimeZones() IsComponent {
	return formatDateList(
		FormatDate(releaseDay).DateStyleNone().TimeStyleLong(),
		FormatDate(releaseDay).DateStyleNone().TimeStyleLong().TimeZone(time.FixedZone("WIB", 7*60*60)),
		FormatDate(releaseDay).DateStyleNone().TimeStyleLong().TimeZone(time.FixedZone("EST", -5*60*60)),
	)
}

func formatDateRelative() IsComponent {
	return formatDateList(
		FormatDate(releaseDay.Add(-45*time.Second)).RelativeTo(releaseDay),
		FormatDate(releaseDay.Add(-3*time.Hour)).RelativeTo(releaseDay),
		FormatDate(releaseDay.Add(-24*time.Hour)).RelativeTo(releaseDay),
		FormatDate(releaseDay.Add(3*24*time.Hour)).RelativeTo(releaseDay),
		FormatDate(releaseDay.Add(-75*24*time.Hour)).RelativeTo(releaseDay),
		FormatDate(releaseDay.Add(2*365*24*time.Hour)).RelativeTo(releaseDay),
	)
}

func formatDateNumeric() IsComponent {
	return formatDateList(
		FormatDate(releaseDay.Add(-24*time.Hour)).RelativeTo(releaseDay).NumericAuto(),
		FormatDate(releaseDay.Add(-24*time.Hour)).RelativeTo(releaseDay).NumericAlways(),
	)
}

func formatDateRelativeLocales() IsComponent {
	return formatDateList(
		FormatDate(releaseDay.Add(-3*time.Hour)).RelativeTo(releaseDay).LocaleGerman(),
		FormatDate(releaseDay.Add(-3*time.Hour)).RelativeTo(releaseDay).LocaleFrench(),
		FormatDate(releaseDay.Add(24*time.Hour)).RelativeTo(releaseDay).LocaleSpanish(),
		FormatDate(releaseDay.Add(-3*time.Hour)).RelativeTo(releaseDay).LocaleJapanese(),
		FormatDate(releaseDay.Add(-3*time.Hour)).RelativeTo(releaseDay).LocaleIndonesian(),
	)
}

func formatDateRefresh() IsComponent {
	return formatDateList(
		FormatDate(time.Now().Add(-3*time.Minute)).Relative().Refresh(),
		FormatDate(releaseDay).DateStyleFull().TimeStyleShort().ReaderLocale(),
	)
}

// formatDateList stacks formatted dates.
func formatDateList(dates ...IsElement) *HtmlElement {
	return Div(dates...).Element().Style(CssGrid(), Gap(1))
}
