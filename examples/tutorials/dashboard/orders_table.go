package dashboard

// statusPalettes colour each order status.
var statusPalettes = map[OrderStatus]Palette{
	StatusPaid:     PaletteGreen,
	StatusShipped:  PaletteBlue,
	StatusRefunded: PaletteOrange,
}

// ordersTable lists the latest orders.
func ordersTable() IsComponent {
	head := Tr().Element()
	for _, column := range []string{"Order", "Customer", "Total", "Status"} {
		head.Children(Th(Text(column)).Element().Style(headCellStyle...))
	}
	body := TBody().Element()
	for _, order := range orders {
		body.Children(Tr(
			Td(Text(order.Number)).Element().Style(cellStyle...),
			Td(Text(order.Customer)).Element().Style(cellStyle...),
			Td(Text(order.Total)).Element().Style(cellStyle...),
			Td(statusBadge(order.Status)).Element().Style(cellStyle...),
		))
	}
	return Table(THead(head), body).Element().Style(tableStyle...)
}

// statusBadge shows a status in its palette's colours.
func statusBadge(status OrderStatus) *HtmlElement {
	badge := Span(Text(string(status))).Element().Style(badgeStyle...)
	SetPalette(badge, statusPalettes[status])
	return badge
}
