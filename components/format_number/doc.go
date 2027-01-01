// Package formatnumber renders a number as text for a locale, formatted
// on the server.
//
// The text is rendered in Go, so it is in the first paint and in static
// pages; the number itself stays in the value attribute of a data
// element, for scripts and machines. Percentages, currencies, units,
// compact and scientific notation, sign display and fraction digits follow
// the options of the browser's Intl.NumberFormat, with the same names.
//
//	FormatNumber(1234.5)                                  // 1,234.5
//	FormatNumber(0.256).Percent()                         // 26%
//	FormatNumber(1999.99).CurrencyEuro().LocaleGerman()   // 1.999,99 €
//	FormatNumber(1_500_000).NotationCompact()             // 1.5M
//	FormatNumber(16).UnitKilometerPerHour()               // 16 km/h
//
// Without a Locale, the number is written for the language of the page it
// is rendered in. The server knows the locales declared here (English,
// British English, German, French, Spanish, Brazilian Portuguese,
// Japanese, Indonesian), and other tags fall back to their language or to
// English; long unit names are English. On a page in a language the
// server does not know, the browser writes the number again in that
// language with Intl.NumberFormat once Alpine starts. Refresh formats the number again in the browser with
// Intl.NumberFormat, which knows every locale, and ReaderLocale formats it
// in the reader's own language.
package formatnumber

//gomix:alias FormatNumber

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
