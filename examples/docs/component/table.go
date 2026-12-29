package component

import "strconv"

func init() {
	Register(ComponentPage{
		Name:        "Table",
		Summary:     "Data in rows and columns, built from native table elements.",
		AlsoKnownAs: []string{"Data table", "Grid", "Table (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTable),
			Demonstrate("Variants", tableVariants),
			Demonstrate("Sizes", tableSizes),
			Demonstrate("Striped", stripedTable),
			Demonstrate("Interactive rows", interactiveTable),
			Demonstrate("Column borders", tableWithColumnBorders),
			Demonstrate("Sticky header", tableWithStickyHeader),
			Demonstrate("Sorted column and footer", sortedTable),
		},
		Parts: []AnatomyPart{
			Anatomy("Table", "table", "The table."),
			Anatomy("TableCaption", "caption", "The table's title."),
			Anatomy("TableHeader", "thead", "The rows that name the columns."),
			Anatomy("TableBody", "tbody", "The rows of data."),
			Anatomy("TableFooter", "tfoot", "The rows that sum up the columns."),
			Anatomy("TableRow", "tr", "A row."),
			Anatomy("TableColumnHeader", "th", "Names a column, or a row with RowHeader."),
			Anatomy("TableCell", "td", "A cell of data."),
			Anatomy("TableScrollArea", "div", "A focusable region that scrolls a wide or tall table."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the scroll area, then into the table's links and buttons."),
			Keystroke("Arrow keys", "Scroll the focused scroll area."),
		},
		Accessibility: []string{
			"Every part is a native table element, so screen readers can move by row and column and announce each cell's headers.",
			"Column headers have scope=\"col\", and row headers scope=\"row\".",
			"A sorted column says so with aria-sort.",
			"The caption names the table; a scroll area needs a label too, such as the caption's text.",
		},
	})
}

func basicTable() IsComponent {
	return Table(
		TableCaption(Text("Products in stock")),
		TableHeader(TableRow(TableColumnHeader(Text("Product")), TableColumnHeader(Text("Price")).Numeric())),
		TableBody(
			TableRow(TableCell(Text("Laptop")), TableCell(Text("$999.00")).Numeric()),
			TableRow(TableCell(Text("Coffee maker")), TableCell(Text("$49.99")).Numeric()),
		),
	)
}

func tableVariants() IsComponent {
	return Div(
		products().VariantLine(),
		products().VariantOutline(),
	).Element().Style(CssGrid(), Gap(8))
}

func tableSizes() IsComponent {
	return Div(
		products().SizeSmall(),
		products().SizeMedium(),
		products().SizeLarge(),
	).Element().Style(CssGrid(), Gap(8))
}

func stripedTable() IsComponent {
	return products().Striped()
}

func interactiveTable() IsComponent {
	return products().Interactive().VariantOutline()
}

func tableWithColumnBorders() IsComponent {
	return products().ColumnBorder().VariantOutline()
}

func tableWithStickyHeader() IsComponent {
	rows := []*TableRowComponent{}
	for _, number := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} {
		rows = append(rows, TableRow(
			TableCell(Text("Invoice "+strconv.Itoa(1000+number))),
			TableCell(Text("$"+strconv.Itoa(number*40)+".00")).Numeric(),
		))
	}
	table := Table(
		TableHeader(TableRow(TableColumnHeader(Text("Invoice")), TableColumnHeader(Text("Amount")).Numeric())),
		TableBody(rows...),
	).StickyHeader().VariantOutline()
	return TableScrollArea(table).Label("Invoices").Component().MaxH(64)
}

func sortedTable() IsComponent {
	return Table(
		TableCaption(Text("Orders this week, largest first")),
		TableHeader(TableRow(
			TableColumnHeader(Text("Customer")),
			TableColumnHeader(Text("Items")).Numeric(),
			TableColumnHeader(Text("Total")).Numeric().SortDescending(),
		)),
		TableBody(
			TableRow(TableColumnHeader(Text("Ada Lovelace")).RowHeader(), TableCell(Text("4")).Numeric(), TableCell(Text("$312.00")).Numeric()),
			TableRow(TableColumnHeader(Text("Grace Hopper")).RowHeader(), TableCell(Text("2")).Numeric(), TableCell(Text("$148.50")).Numeric()).Selected(),
			TableRow(TableColumnHeader(Text("Alan Turing")).RowHeader(), TableCell(Text("1")).Numeric(), TableCell(Text("$42.00")).Numeric()),
		),
		TableFooter(TableRow(
			TableColumnHeader(Text("Total")).RowHeader(),
			TableCell(Text("7")).Numeric(),
			TableCell(Text("$502.50")).Numeric(),
		)),
	).VariantOutline().PaletteBlue()
}

// products is the table the examples share.
func products() *TableRootComponent {
	return Table(
		TableHeader(TableRow(
			TableColumnHeader(Text("Product")),
			TableColumnHeader(Text("Category")),
			TableColumnHeader(Text("Price")).Numeric(),
		)),
		TableBody(
			TableRow(TableCell(Text("Laptop")), TableCell(Text("Electronics")), TableCell(Text("$999.00")).Numeric()),
			TableRow(TableCell(Text("Coffee maker")), TableCell(Text("Home")), TableCell(Text("$49.99")).Numeric()),
			TableRow(TableCell(Text("Desk chair")), TableCell(Text("Furniture")), TableCell(Text("$150.00")).Numeric()),
			TableRow(TableCell(Text("Headphones")), TableCell(Text("Electronics")), TableCell(Text("$199.00")).Numeric()),
		),
	)
}
