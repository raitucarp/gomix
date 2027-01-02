// Package virtual_list renders a list of thousands of rows that keeps only
// the rows in view in the page, and fetches more as the reader scrolls.
//
// The server renders the first page of rows. A small script then keeps a
// window of them in the list, the rows above and below becoming padding,
// and asks the address for the next page, adding offset and limit, as the
// reader nears the end. Every row has the same height. Without JavaScript
// the list shows its first page and a link to the next.
//
//	virtual_list.Root("/payments/rows", rows...).
//		Total(12000).RowHeight(48).
//		Next("/payments?offset=50").Label("Payments")
//
// The route reads the window with ReadWindow and answers with Rows, which
// numbers the rows from the offset among the total:
//
//	window := virtual_list.ReadWindow(request, 50)
//	return virtual_list.Rows(window, 12000, rowsFor(window)...)
package virtual_list

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
