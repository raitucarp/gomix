// Package formatbyte renders a size in bytes or bits as readable text for
// a locale, formatted on the server.
//
// The size is scaled to the largest unit it reaches, in decimal units
// (kB, MB: powers of 1000) or binary ones (KiB, MiB: powers of 1024), and
// rounded to two fraction digits. The exact count stays in the value
// attribute of a data element.
//
//	FormatByte(1_450_000)                         // 1.45 MB
//	FormatByte(1_450_000).UnitSystemBinary()      // 1.38 MiB
//	FormatByte(1_450_000).UnitBit()               // 1.45 Mb
//	FormatByte(1_450_000).UnitDisplayLong()       // 1.45 megabytes
//
// Numbers follow the locale with the server's FormatNumber. Without a
// Locale, the size is written for the language of the page it is rendered
// in, and on a page in a language the server does not know, the browser
// writes it again in that language with Intl once Alpine starts; Refresh
// and ReaderLocale format the size again in the browser with Intl.
package formatbyte

//gomix:alias FormatByte

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
