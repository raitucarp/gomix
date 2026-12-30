package component

func init() {
	Register(ComponentPage{
		Name:        "DownloadButton",
		Summary:     "A button that saves a file: one at an address, or data the page carries.",
		AlsoKnownAs: []string{"DownloadTrigger", "Download link"},
		Examples: []Demonstration{
			Demonstrate("Text the page carries", textDownload),
			Demonstrate("A file at an address", urlDownload),
			Demonstrate("Generated data", generatedDownload),
		},
		Parts: []AnatomyPart{
			Anatomy("DownloadButton", "a", "A link with the download attribute, styled as a button."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter", "Saves the file."),
		},
		Accessibility: []string{
			"The button is a native link with the download attribute: the browser saves the file without a script, and the link is announced with its label.",
			"Data and Text are carried in a data: address; keep them small, and use URL for large files.",
		},
	})
}

func textDownload() IsComponent {
	return DownloadButton("notes.txt", Text("Download notes")).Text("Remember to water the plants.")
}

func urlDownload() IsComponent {
	return DownloadButton("gomix-home.html", Text("Save the home page")).URL("/").VariantOutline()
}

func generatedDownload() IsComponent {
	return DownloadButton("prices.csv", Text("Export as CSV")).
		Text("product,price\nTea,3.50\nCake,4.25\n").
		MimeTypeCSV().
		VariantSubtle().
		PaletteGreen()
}
