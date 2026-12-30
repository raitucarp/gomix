package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   11,
		Slug:    "highlight",
		Title:   "Syntax highlighting",
		Summary: "Colour source code on the server with Chroma, in light and dark mode, with no script.",
		Icon:    AddonIcon("highlight"),
		Content: highlightPage,
	})
}

func highlightPage() IsComponent {
	return Content(
		Headline("Syntax highlighting"),
		Lead("The highlight addon colours source code on the server, with Chroma. A page gets no highlighting script, only the CSS of the colours its code uses, for light mode and dark mode."),
		Subheading("Install"),
		Paragraph("HighlightAddon highlights every code block of every page as the page renders. Its options pick the colour styles and the tab width; this site installs it like this:"),
		CodeListing(highlightInstallSnippet),
		Paragraph("HighlightLight and HighlightDark each take one of Chroma's styles, such as HighlightStyleGitHub, HighlightStyleNord or HighlightStyleCatppuccinMocha; HighlightBoth uses one style in both modes. Without options, the addon uses Catppuccin Latte and Mocha and tabs four spaces wide. HighlightLineNumbers numbers every block, and HighlightTransparentBackground keeps the background around each block instead of the style's own."),
		Note("One app highlights one way: the addon's options apply to every page, so this page cannot show two styles side by side. Switch the theme in the header to see the dark style."),

		Subheading("Code blocks"),
		Paragraph("HighlightCode makes a block from source code, in Go unless a language method says otherwise."),
		Example("Go", highlightGo),
		Paragraph("Language takes a HighlightLanguage, and each language has a shortcut: LanguageGo, LanguageHtml, LanguageCss, LanguageJavaScript, LanguageTypeScript, LanguageJson, LanguageYaml, LanguageToml, LanguageSql, LanguageGraphQL, LanguageShell, LanguagePowerShell, LanguageDockerfile, LanguageMarkdown, LanguageDiff and LanguagePlainText."),
		Example("Other languages", highlightLanguages),

		Subheading("Line numbers and marked lines"),
		Paragraph("LineNumbers numbers a block's lines. HighlightLines marks the lines it lists, counted from 1, and HighlightRange marks a run of them, to point the reader at what changed or what matters."),
		Example("Numbered, with two lines marked", highlightMarkedLines),
		Example("A range of lines", highlightRange),

		Subheading("Long lines"),
		Paragraph("A block scrolls sideways when a line is too long for it. Wrap breaks long lines instead, and indents each continuation past the line's own indentation, so it does not read as a line of its own."),
		Example("Wrapped lines", highlightWrap),

		Subheading("Background"),
		Paragraph("Transparent keeps the background of the element around one block, for a block inside a card or a panel of its own colour."),
		Example("A block on a card", highlightTransparent),

		Subheading("Blocks written as HTML"),
		Paragraph("The addon highlights any pre element that holds one code element naming its language, with a class such as language-go or a data-language attribute. A block rendered from Markdown is highlighted like one built in Go."),
		pageLinks(pageLink{"Addon: Markdown", "/addons/markdown"}),
	)
}
