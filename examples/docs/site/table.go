package site

// DataTable shows rows of text under column headings. A table wider
// than the page scrolls on its own, so the page does not.
func DataTable(columns []string, rows ...[]string) *HtmlElement {
	head := Tr().Element()
	for _, column := range columns {
		head.Children(Th(Text(column)).Element().Style(headCellStyle...))
	}
	body := TBody().Element()
	for _, row := range rows {
		line := Tr().Element().Style(rowStyle...)
		for _, cell := range row {
			line.Children(Td(Text(cell)).Element().Style(cellStyle...))
		}
		body.Children(line)
	}
	return scrollingTable(Table(THead(head), body).Element().Style(tableStyle...))
}

// scrollingTable puts table in a box that scrolls sideways when the
// table is wider than the page, as on a phone.
func scrollingTable(table *HtmlElement) *HtmlElement {
	return Div(table).Element().Style(OverflowXAuto(), OverflowYHidden())
}
