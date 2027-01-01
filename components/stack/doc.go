// Package stack renders Stack: children in a column (or a row) with even
// space between them, and optionally a separator line between each pair.
// HStack and VStack are a centred row and a centred column.
//
//	Stack(
//		Text("Order placed"),
//		Text("Shipped"),
//		Text("Delivered"),
//	).Gap(4).Separator()
package stack

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
