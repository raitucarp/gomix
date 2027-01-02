package component

import "strconv"

func init() {
	Register(ComponentPage{
		Name:        "VirtualList",
		Summary:     "A list of thousands of rows that keeps only the rows in view in the page, and fetches more as the reader scrolls.",
		AlsoKnownAs: []string{"Virtual scroll", "Windowed list", "Infinite list"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicVirtualList),
			Demonstrate("Fetched as the reader scrolls", fetchedVirtualList),
			Demonstrate("Taller rows", tallVirtualList),
		},
		Parts: []AnatomyPart{
			Anatomy("VirtualList", "div", "Holds the viewport and the live region that says how many rows are loaded."),
			Anatomy("viewport", "div", "A focusable region that scrolls, named by Label."),
			Anatomy("list", "ul", "The rows in the window, with the rows above and below as padding."),
			Anatomy("VirtualListRow", "li", "One row, numbered among the list's total; every row has the list's row height."),
			Anatomy("next link", "a", "The link to the next page, for pages without JavaScript."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the list's viewport."),
			Keystroke("Arrow Up, Arrow Down, Page Up, Page Down", "Scroll the focused list; rows are added as they come into view."),
		},
		Accessibility: []string{
			"Every row carries aria-setsize and aria-posinset, so assistive technology says its place among all the rows, not only those in the page.",
			"The viewport is a focusable region, so the list scrolls from the keyboard.",
			"A polite live region says when more rows are loaded.",
			"Without JavaScript the list shows its first page and a link to the next.",
		},
	})
}

func basicVirtualList() IsComponent {
	var rows []*VirtualListRowComponent
	for number := 1; number <= 200; number++ {
		rows = append(rows, VirtualListRow(Text("Row "+strconv.Itoa(number))))
	}
	return VirtualList("/rows", rows...).Total(200).Label("Two hundred rows")
}

func fetchedVirtualList() IsComponent {
	var rows []*VirtualListRowComponent
	for number := 1; number <= 50; number++ {
		rows = append(rows, VirtualListRow(Text("Payment "+strconv.Itoa(10000+number))))
	}
	return VirtualList("/payments/rows", rows...).
		Total(12000).PageSize(50).
		Next("/payments?offset=50").
		Label("Payments")
}

func tallVirtualList() IsComponent {
	var rows []*VirtualListRowComponent
	for number := 1; number <= 100; number++ {
		rows = append(rows, VirtualListRow(
			Stack(
				StyledText(Text("Order "+strconv.Itoa(number))),
				StyledText(Text("Placed by customer "+strconv.Itoa(500+number))).SizeSmall(),
			).Gap(0),
		))
	}
	return VirtualList("/orders/rows", rows...).Total(100).RowHeight(64).Label("Orders")
}
