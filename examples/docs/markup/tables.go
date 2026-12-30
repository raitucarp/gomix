package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   8,
		Slug:    "tables",
		Title:   "Tables",
		Summary: "Tables of data with captions, header cells and row groups that screen readers understand.",
		Content: tablesPage,
	})
}

func tablesPage() IsComponent {
	return Content(
		Headline("Tables"),
		Lead("Tables lay data out in rows and columns, with headers that screen readers read along with every cell."),
		Paragraph("Tables are for data in rows and columns. Caption names the table; THead, TBody and TFoot group its rows; Th's Scope says whether a header cell heads a column or a row, which lets screen readers read each cell with its headers."),
		Example("A table of data", dataTable),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
