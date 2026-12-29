package site

// DataTable shows rows of text under column headings.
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
	return Table(THead(head), body).Element().Style(tableStyle...)
}
