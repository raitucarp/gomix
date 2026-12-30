package guide

func init() {
	Register(DocumentationPage{
		Section:    Guides,
		Order:      10,
		Slug:       "fonts",
		Title:      "Fonts",
		Summary:    "Pick a Google Fonts family, load it, apply it, and give it fallbacks.",
		Content:    fonts,
		Parameters: []AppParam{fontsTheme},
	})
}

func fonts() IsComponent {
	return Content(
		Headline("Fonts"),
		Lead("Give a site its own type: pick a family from Google Fonts, load it, apply it to elements, and choose what shows when it is not there."),
		Subheading("1. Pick a family"),
		Paragraph("The google-fonts addon knows all 1,899 families. Browse the specimens and the catalogue on its page: for each family the catalogue gives two Go names, the loader (UseGoogleFontLora) and the style (GoogleFontLora)."),
		RelatedLinks(RelatedLink{Title: "Google Fonts: specimens and catalogue", Path: "/addons/google-fonts"}),
		Paragraph("Add the module, and include addons/google-fonts in your alias file, so both names are yours to write."),
		Subheading("2. Load it"),
		Paragraph("Install links the family's stylesheet on every page. Before that, the loader's methods choose what to download: fewer styles and characters mean a smaller download."),
		CodeListing(fontsOptionsSnippet),
		Paragraph("For a font one page alone uses, link its stylesheet from that page's content instead:"),
		CodeListing(fontsOnePageSnippet),
		Subheading("3. Apply it"),
		Paragraph("Put the family's style on an element; the element and everything in it use the family."),
		Example("A heading in Playfair Display", playfairHeading),
		Subheading("4. Add fallbacks"),
		Paragraph("A style names the family alone. Until the font arrives, or if it never does, the browser falls back to its default font, which may look nothing like it. For a fallback of your choosing, put the family at the head of one of the theme's font stacks and apply the stack: FontSans, FontSerif or FontMono."),
		CodeListing(fontsInstallSnippet),
		Paragraph("This page has such a theme of its own, with Lora at the head of its serif stack, so FontSerif below means Lora, then Georgia, then any serif:"),
		Example("Lora with fallbacks through the theme", serifWithFallback),
		Paragraph("DisplaySwap asks the browser to show the fallback at once and swap in the font when it arrives, rather than hide the text while it waits."),
		Subheading("5. Names with digits"),
		Paragraph("CSS reads a family name without quotes only if none of its words starts with a digit: Lora and Playfair Display are fine, Press Start 2P and Source Sans 3 are not. The style functions write names without quotes, so for those families put the name in a theme font stack yourself, quoted with strconv.Quote:"),
		CodeListing(fontsQuotedSnippet),
		Paragraph("The Google Fonts page lists every family this affects."),
		Subheading("Checklist"),
		Bullets(
			"Load only the weights, styles and characters you use.",
			"Use DisplaySwap, so text shows while the font downloads.",
			"Apply families through a theme stack with fallbacks, not the bare style, for body text.",
			"Quote names with a word that starts with a digit.",
			"Link a font from a page's content when only that page needs it.",
		),
	)
}
