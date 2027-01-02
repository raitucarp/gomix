// Package formatdate renders a date and time as text for a locale, or as
// a time relative to now: Gomix's companion to FormatNumber, formatted on
// the server.
//
// The text is rendered in Go, so it is in the first paint and in static
// pages; the instant itself stays in the datetime attribute of a time
// element. Date and time styles follow those of the browser's
// Intl.DateTimeFormat, and relative times those of
// Intl.RelativeTimeFormat.
//
//	FormatDate(launch)                                // Dec 29, 2026
//	FormatDate(launch).DateStyleFull().LocaleGerman() // Dienstag, 29. Dezember 2026
//	FormatDate(launch).DateStyleShort().TimeStyleShort()
//	FormatDate(comment.Posted).Relative()             // 3 hours ago
//
// Without a Locale, the date is written for the language of the page it
// is rendered in. The server writes dates, times and relative times in
// every language gomix speaks, with the Unicode CLDR's month and weekday
// names, patterns and words: Dienstag, 29. Dezember 2026 in German,
// 2026년 12월 29일 화요일 in Korean, 3 nappal ezelőtt in Hungarian. Dates are
// Gregorian and written in the digits of the language's default numbering
// system, as Intl writes them: ২৯ ডিসেম্বর, ২০২৬ in Bengali. Other tags
// fall back to the closest of those languages, or to English; only on a
// page in a language gomix does not speak does the browser write the
// date, and a relative time's title, again in that language with Intl
// once Alpine starts. Refresh formats the date again in the browser with
// Intl, which knows every locale, and keeps relative times current as
// time passes; ReaderLocale formats it in the reader's own language and
// time zone.
package formatdate

//gomix:alias FormatDate

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
//go:generate go run ./internal/cldrgenerator
