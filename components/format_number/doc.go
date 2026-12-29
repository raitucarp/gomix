// Package formatnumber renders a number as text for a locale: Chakra UI's
// FormatNumber, formatted on the server.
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
// The server knows the locales declared here (English, British English,
// German, French, Spanish, Brazilian Portuguese, Japanese, Indonesian),
// and other tags fall back to their language or to English; long unit
// names are English. Refresh formats the number again in the browser with
// Intl.NumberFormat, which knows every locale, and ReaderLocale formats it
// in the reader's own language.
package formatnumber

//gomix:alias FormatNumber

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
