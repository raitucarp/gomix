package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   10,
		Slug:    "markdown",
		Title:   "Markdown",
		Summary: "Markdown rendered as gomix elements: CommonMark, GitHub's flavour and its extensions, with components written as tags.",
		Icon:    AddonIcon("markdown"),
		Content: markdownPage,
	})
}

func markdownPage() IsComponent {
	return Content(
		Headline("Markdown"),
		Lead("The markdown addon renders Markdown as gomix elements, set in the prose style of the theme. It reads CommonMark, GitHub Flavored Markdown and the common extensions, and turns the tags you register into gomix components, as JSX does."),
		Subheading("Install"),
		CodeListing(markdownGetSnippet),
		CodeListing(markdownInstallSnippet),
		Paragraph("Markdown is rendered on the server, when the page is: it needs no JavaScript and loads nothing in the browser. Keep long Markdown in a file and embed it, rather than writing it in a Go string."),

		Subheading("GitHub Flavored Markdown"),
		Paragraph("Markdown reads the source as GitHub does unless you choose another flavour: tables, strikethrough, task lists, links found in text, footnotes, emoji shortcodes such as :anchor:, and an id on every heading so a link can point at it."),
		CodeFile("guide.md", harbourGuide),
		Example("A guide written in Markdown", markdownGuide),

		Subheading("Flavours and extensions"),
		Paragraph("FlavourCommonMark reads CommonMark alone, the standard every flavour builds on. FlavourExtra adds the definition lists of PHP Markdown Extra and the smart punctuation of SmartyPants: curly quotes, dashes and ellipses."),
		CodeFile("glossary.md", harbourGlossary),
		Example("Definition lists and smart punctuation", markdownGlossary),
		Paragraph("Each extension also comes on its own, on top of any flavour: Footnotes, DefinitionLists, Typographer, Emoji and HeadingIds. HardWraps keeps every line break of a paragraph, as a chat message does."),

		Subheading("Highlighted code blocks"),
		Paragraph("CodeBlocks renders each fenced code block with a function of yours, given the block's language and its source. With the highlight addon, code in Markdown is highlighted like the rest of the site."),
		CodeFile("script.md", harbourScript),
		Example("Code blocks through the highlight addon", markdownHighlighted),

		Subheading("Components in Markdown"),
		Paragraph("RegisterComponents turns tags into gomix components. MarkdownTag names a tag and the constructor it calls; the tag's content becomes the component's children. A tag that was not registered is never a component."),
		Paragraph("Attributes call the component's own methods: variant=\"solid\" calls VariantSolid(), status=\"warning\" calls StatusWarning(), an attribute with no value such as closable calls Closable(), and a value a method takes, such as count=\"3\", is converted to its type. An id, a title, a role and aria- or data- attributes no method takes are kept on the element."),
		CodeFile("notice.md", ferryNotice),
		Example("An alert, a badge and a key, written as tags", markdownComponents),
		Paragraph("Markdown inside a tag is read as Markdown when a blank line sets it apart from the tags, as CommonMark reads HTML blocks. A tag that closes itself, such as <Separator />, holds nothing."),

		Subheading("Replacing HTML elements"),
		Paragraph("Registering the name of an HTML element renders every such element of the Markdown as the component, whether the Markdown wrote it as a tag or in its own syntax. Here every > quote becomes a Blockquote."),
		CodeFile("quote.md", quotedNotice),
		Example("Quotes as the Blockquote component", markdownQuote),

		Subheading("Props"),
		Paragraph("A constructor that takes MarkdownProps is given the tag's attributes and children as they are, to build anything from them. Tags inside it that were not registered, such as AlertTitle here, are left out, and their text kept."),
		Example("An alert rendered as a card", markdownProps),

		Subheading("Raw HTML"),
		Paragraph("Markdown from people you do not trust is safe to render: raw HTML is left out, scripts with their text, and links to javascript: addresses lose their address. Only registered tags pass, and only safe attributes."),
		CodeFile("notice.md", rawNotice),
		Example("Raw HTML left out", markdownRawHTML),
		Paragraph("AllowHTML keeps raw HTML as it is, for Markdown you wrote yourself. A script in it then runs, so never allow HTML in Markdown that someone else wrote."),
		CodeFile("trusted.md", trustedNotice),
		Example("Raw HTML kept, for trusted Markdown", markdownTrustedHTML),

		Subheading("Every function"),
		DataTable(
			[]string{"Function", "What it does"},
			[]string{"Markdown(source)", "Renders Markdown source in the prose style of the theme, read as GitHub reads it."},
			[]string{"Flavour(flavour)", "FlavourCommonMark, FlavourGitHub or FlavourExtra, also as the methods of those names."},
			[]string{"Footnotes(), DefinitionLists(), Typographer(), Emoji(), HeadingIds()", "Turn on one extension, on top of the flavour."},
			[]string{"HardWraps()", "Keeps each line break of a paragraph."},
			[]string{"CodeBlocks(render)", "Renders fenced code blocks with a function given the language and the source."},
			[]string{"RegisterComponents(tags...)", "Renders the registered tags as components."},
			[]string{"MarkdownTag(name, constructor)", "A tag and the constructor of its component: one taking nothing, children, or MarkdownProps."},
			[]string{"AllowHTML()", "Keeps raw HTML, for trusted Markdown."},
			[]string{"Bare()", "Leaves out the prose style."},
		),
		ExternalLink("GitHub Flavored Markdown", "https://github.github.com/gfm/"),
	)
}
