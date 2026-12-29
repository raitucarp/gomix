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
// The server knows the locales declared here, and other tags fall back
// to their language or to English. Refresh formats the date again in the
// browser with Intl, which knows every locale, and keeps relative times
// current as time passes; ReaderLocale formats it in the reader's own
// language and time zone.
package formatdate

//gomix:alias FormatDate

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/format_number -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
