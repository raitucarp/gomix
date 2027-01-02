package component

func init() {
	Register(ComponentPage{
		Name:        "PrintDocument",
		Summary:     "A page laid out for printing: margins and orientation, controls left off the paper, and parts kept whole on one page.",
		AlsoKnownAs: []string{"Print layout", "Print stylesheet", "Printable page"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPrintDocument),
			Demonstrate("Margins and orientation", printDocumentLayout),
			Demonstrate("Page breaks and parts kept together", printDocumentPages),
			Demonstrate("Links without their addresses", printDocumentLinks),
		},
		Parts: []AnatomyPart{
			Anatomy("PrintDocument", "div", "The document: its margins, orientation and whether links print their addresses."),
			Anatomy("PrintDocumentScreenOnly", "div", "Content shown on screen and left off the paper, such as a print button."),
			Anatomy("PrintDocumentPrintOnly", "div", "Content shown only on paper, such as where the page was printed from."),
			Anatomy("PrintDocumentKeepTogether", "div", "Content printed on one page when it fits, such as a heading with its paragraph."),
			Anatomy("PrintDocumentPageBreak", "div", "Starts a new page when printed; it shows nothing on screen."),
		},
		Accessibility: []string{
			"On screen the document looks as it always does; the print layout applies only when the page is printed or saved as a PDF.",
			"Navigation, search, toolbars and buttons inside the document are left off the paper, where they cannot be used.",
			"Links print their addresses after their text, so a reader of the paper can still follow them.",
			"Figures, tables and code are kept whole on one page where they fit, so they are never split from their headings.",
		},
	})
}

func basicPrintDocument() IsComponent {
	return PrintDocument(
		PrintDocumentScreenOnly(Alert(AlertTitle(Text("Use your browser's print command to print this invoice.")))),
		Heading(Text("Invoice 1042")),
		StyledText(Text("Harbour Books, 12 Quay Street. Due on 31 January.")),
		ProductTable(),
		PrintDocumentPrintOnly(StyledText(Text("Thank you for your order."))),
	)
}

func printDocumentLayout() IsComponent {
	return PrintDocument(
		Heading(Text("Quarterly stock report")),
		StyledText(Text("A wide table prints best on pages turned on their side, with narrow margins.")),
		ProductTable(),
	).MarginNarrow().OrientationLandscape()
}

func printDocumentPages() IsComponent {
	return PrintDocument(
		PrintDocumentKeepTogether(
			Heading(Text("1. Summary")),
			StyledText(Text("The heading prints on the same page as this paragraph.")),
		),
		PrintDocumentPageBreak(),
		PrintDocumentKeepTogether(
			Heading(Text("2. Details")),
			StyledText(Text("This section starts on a new page when printed.")),
		),
	).MarginWide()
}

func printDocumentLinks() IsComponent {
	return PrintDocument(
		StyledText(Text("Questions about this order? ")),
		Link(Text("Contact support")).Href("/support"),
	).HideLinkAddresses()
}
