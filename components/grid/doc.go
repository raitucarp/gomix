// Package grid renders Grid: a CSS grid of children, with its columns,
// rows, gaps and flow as options, and GridItem for children that span or
// start at given tracks.
//
//	Grid(
//		GridItem(Text("Header")).ColumnSpanFull(),
//		GridItem(Text("Sidebar")),
//		GridItem(Text("Content")).ColumnSpan(2),
//	).Columns(3).Gap(4)
package grid

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
