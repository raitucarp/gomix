package addon

func highlightGo() IsComponent {
	return HighlightCode(highlightServerSource)
}

func highlightLanguages() IsComponent {
	return Box(
		HighlightCode(highlightQuerySource).LanguageSql(),
		HighlightCode(highlightConfigSource).LanguageJson(),
		HighlightCode(highlightStylesheetSource).LanguageCss(),
	).Style(CssFlex(), FlexCol(), Gap(3))
}

func highlightMarkedLines() IsComponent {
	return HighlightCode(highlightServerSource).LineNumbers().HighlightLines(10, 14)
}

func highlightRange() IsComponent {
	return HighlightCode(highlightQuerySource).LanguageSql().LineNumbers().HighlightRange(2, 4)
}

func highlightWrap() IsComponent {
	return HighlightCode(highlightLongLineSource).LineNumbers().Wrap()
}

func highlightTransparent() IsComponent {
	return Card(
		CardHeader(CardTitle(Text("Stylesheet"))),
		CardBody(HighlightCode(highlightStylesheetSource).LanguageCss().Transparent()),
	)
}
