// Package formatbyte renders a size in bytes or bits as readable text for
// a locale: Chakra UI's FormatByte, formatted on the server.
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
// Numbers follow the locale with the server's FormatNumber; Refresh and
// ReaderLocale format the size again in the browser with Intl.
package formatbyte

//gomix:alias FormatByte

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/format_number -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
