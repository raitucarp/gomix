package site

// ElementTable is a table like DataTable whose cells hold elements, such
// as code, a preview or a link, rather than plain text.
func ElementTable(columns []string, rows ...[]IsElement) *HtmlElement {
	head := Tr().Element()
	for _, column := range columns {
		head.Children(Th(Text(column)).Element().Style(headCellStyle...))
	}
	body := TBody().Element()
	for _, row := range rows {
		line := Tr().Element().Style(rowStyle...)
		for _, cell := range row {
			line.Children(Td(cell).Element().Style(cellStyle...))
		}
		body.Children(line)
	}
	return Div(Table(THead(head), body).Element().Style(tableStyle...)).Element().Style(OverflowXAuto(), OverflowYHidden())
}
