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
// is rendered in. The server writes relative times in every language
// gomix speaks, with the words and plural forms of the Unicode CLDR:
// 3 nappal ezelőtt in Hungarian, 5 дней назад in Russian. It writes dates
// and times in the locales declared here, and other tags fall back to
// their language or to English; on a page in a language the server does
// not know, the browser writes the date, and a relative time's title,
// again in that language with Intl once Alpine starts. Refresh formats the date again
// in the browser with Intl, which knows every locale, and keeps relative
// times current as time passes; ReaderLocale formats it in the reader's
// own language and time zone.
package formatdate

//gomix:alias FormatDate

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
//go:generate go run ./internal/cldrgenerator
