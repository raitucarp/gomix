package addon

func loraHeading() IsComponent {
	lora := UseGoogleFontLora().Italic().DisplaySwap()
	return Div(
		HtmlLink().Rel(RelStylesheet).Href(lora.Link()),
		H3(Text("A heading in Lora italic")).Element().Style(GoogleFontLora(), Italic(), Text2xl()),
	)
}

func monoWeight() IsComponent {
	mono := UseGoogleFontJetBrainsMono().Weight(700).Text("0123456789")
	return Div(
		HtmlLink().Rel(RelStylesheet).Href(mono.Link()),
		Span(Text("0123456789")).Element().Style(GoogleFontJetBrainsMono(), FontBold(), Text2xl()),
	)
}

func digitFamily() IsComponent {
	mPlus := UseGoogleFontMPlus1P().DisplaySwap().Text("M PLUS 1p, a family with a digit")
	return Div(
		HtmlLink().Rel(RelStylesheet).Href(mPlus.Link()),
		P(Text("M PLUS 1p, a family with a digit")).Element().Style(GoogleFontMPlus1P(), TextXl()),
	)
}
