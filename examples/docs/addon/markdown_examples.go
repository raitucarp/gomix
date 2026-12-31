package addon

func markdownGuide() IsComponent {
	return Markdown(harbourGuide)
}

func markdownGlossary() IsComponent {
	return Markdown(harbourGlossary).FlavourExtra()
}

func markdownHighlighted() IsComponent {
	return Markdown(harbourScript).CodeBlocks(func(language string, source string) IsElement {
		return HighlightCode(source).Language(HighlightLanguage(language))
	})
}

func markdownComponents() IsComponent {
	return Markdown(ferryNotice).RegisterComponents(
		MarkdownTag("Alert", Alert),
		MarkdownTag("AlertTitle", AlertTitle),
		MarkdownTag("AlertDescription", AlertDescription),
		MarkdownTag("Badge", Badge),
		MarkdownTag("Kbd", Kbd),
	)
}

func markdownQuote() IsComponent {
	return Markdown(quotedNotice).RegisterComponents(
		MarkdownTag("blockquote", Blockquote),
	)
}

func markdownProps() IsComponent {
	return Markdown(ferryNotice).RegisterComponents(
		MarkdownTag("Alert", func(props MarkdownProps) IsElement {
			return Card(CardBody(props.Children...)).VariantOutline()
		}),
		MarkdownTag("Badge", Badge),
	)
}

func markdownRawHTML() IsComponent {
	return Markdown(rawNotice)
}

func markdownTrustedHTML() IsComponent {
	return Markdown(trustedNotice).AllowHTML()
}
