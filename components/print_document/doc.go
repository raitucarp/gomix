// Package print_document lays out a page for printing: page margins and
// orientation, navigation and controls left off the paper, link
// addresses written after their links, and figures, tables and code kept
// whole on one page.
//
// On screen the document looks as it always does; the print layout
// applies only when the page is printed or saved as a PDF.
//
//	print_document.Root(
//		print_document.ScreenOnly(Button(Text("Print"))),
//		Heading(Text("Invoice 1042")),
//		table.Root(...),
//		print_document.PageBreak(),
//		print_document.PrintOnly(Text("Thank you for your order.")),
//	).MarginNarrow().OrientationLandscape()
package print_document

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
