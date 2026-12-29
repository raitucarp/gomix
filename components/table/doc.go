// Package table renders data in rows and columns: Chakra UI's Table and
// Open UI's Table.
//
// Every part is the native table element, so browsers and assistive
// technology read the table as one: headers name their columns with
// scope, and a sorted column says so with aria-sort. Options add lines,
// stripes, hover highlighting and a sticky header; ScrollArea lets a wide
// or tall table scroll inside the page.
//
//	Table(
//		TableCaption(Text("Orders this week")),
//		TableHeader(TableRow(TableColumnHeader(Text("Order")), TableColumnHeader(Text("Total")).Numeric())),
//		TableBody(TableRow(TableCell(Text("#1042")), TableCell(Text("$42.00")).Numeric())),
//	).VariantOutline().Striped()
package table

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
