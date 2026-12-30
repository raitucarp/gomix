package guide

func playfairHeading() IsComponent {
	playfair := UseGoogleFontPlayfairDisplay().DisplaySwap()
	return Div(
		HtmlLink().Rel(RelStylesheet).Href(playfair.Link()),
		H3(Text("The Harbour Journal")).Element().Style(GoogleFontPlayfairDisplay(), Text3xl()),
	)
}

func serifWithFallback() IsComponent {
	lora := UseGoogleFontLora().DisplaySwap()
	return Div(
		HtmlLink().Rel(RelStylesheet).Href(lora.Link()),
		P(Text("Set in Lora; in Georgia, then any serif, until Lora arrives or if it cannot.")).Element().Style(FontSerif(), TextLg()),
	)
}
