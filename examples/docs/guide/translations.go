package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   16,
		Slug:    "translations",
		Title:   "Translations and languages",
		Summary: "Messages in JSON, typed methods to say them, plural forms in every language, and a site served in many languages.",
		Content: translations,
	})
}

func translations() IsComponent {
	return Content(
		Headline("Translations and languages"),
		Lead("Write each message once per language in a JSON file, and gomix gives you a typed Go method for it. A page says every message in its own language, with the plural form that language needs, and a site can serve every page in every language it speaks."),

		Subheading("A catalog of messages"),
		Paragraph("A catalog is a folder holding one JSON file per language, named by the language's tag: en.json, id.json, pt-BR.json. The source language's file has every message; the others may leave some out, which then fall back to a broader language, from es-MX to es-419 to es, and at last to the source language. Name each message as a Go method, such as PageOf."),
		CodeListing(translationsCatalogSnippet),
		Bullets(
			"{name} takes text and {name:number} a whole number. Write a brace as {{ or }}.",
			"A message whose value is an object has a form for each plural category of the Unicode CLDR: zero, one, two, few, many and other. Every message needs other.",
			"The form is chosen by the number named count, or by the only number.",
		),

		Subheading("Typed methods"),
		Paragraph("The gomix messages command reads the catalog and checks every file as the program will: each message parses, and each translation has the source's placeholders. It then writes messages.go, with a method for each message taking its placeholders as parameters. A misspelt message or a missing argument fails to compile, and the rest of your code never writes a key."),
		CodeListing(translationsGenerateSnippet),
		CodeListing(translationsGeneratedSnippet),

		Subheading("Saying a phrase"),
		Paragraph("A method returns a phrase: a message with its arguments, in no language yet. Translation puts one in a page as text, and AriaTranslation, TitleTranslation and AttributeTranslation put one in an attribute. The page says each in its own language as it renders, so the HTML it sends is already translated, before any script runs."),
		CodeListing(translationsUseSnippet),
		Paragraph("A part of a page can be in another language: InLanguage sets its lang, and dir from its script, and the phrases inside are said in that language. The first line is in this page's language, or English where the guide's catalog lacks it; the second sits in a part marked Indonesian. A phrase's In says it in any language you name, for text outside a page."),
		Example("A phrase on this page, and in Indonesian", greetingOnThisPage),

		Subheading("Plural forms"),
		Paragraph("Languages count differently. English has a form for one and another for the rest; Indonesian and Japanese have one form for every count; French uses its singular for 0 as well as 1; Russian and Polish change form with the last digits; Arabic has six forms. gomix follows the plural rules of the Unicode CLDR for every language, so one call gives each its right form."),
		Example("One message in seven languages", basketInSevenLanguages),
		Paragraph("Each card sets lang and dir from its language, so screen readers pronounce it and the Arabic card runs right to left."),

		Subheading("Components in every language"),
		Paragraph("gomix's own components speak the forty languages below with nothing for you to write: a close button's label, a carousel's slide controls, a calendar's month buttons and a file upload's dropzone are said in the page's language, or a part's InLanguage, before any script runs."),
		Paragraph("Some words are only known once the reader acts, such as how many files were chosen or how strong a password is. For these a page writes a template: the message in its language with the placeholders left in. The component's script finishes it with the gomixSay Alpine magic, which picks the plural form with the browser's own CLDR rules for the closest lang. Choose files or type a password in each card."),
		Example("The same components in four languages", componentsInFourLanguages),

		Subheading("A site in many languages"),
		Paragraph("SiteLanguages names the languages a site speaks, its default first. Every page is served in the default language at its own path and in each other language under its tag: /rye/ and /id/rye/. A static build writes them all."),
		CodeListing(translationsSiteSnippet),
		Bullets(
			"Each page says its phrases in its language, and sets lang on <html>, with dir=rtl for a language written right to left, such as Arabic, Hebrew, Persian or Urdu.",
			"Links to pages in the site point at the same language: /rye/ becomes /id/rye/ on an Indonesian page. Files such as /feed.xml are left alone, and so are fragments' and the router's addresses, which follow the language too.",
			"Web sockets and event streams are served under each language's tag too, and htmx opens them there from a page in another language, so the components they send are in the page's language.",
			"PageTitleTranslation names a page with a phrase, said in the page's language in its title, inside the title template, and in its link previews.",
			"A page's Language says which it is in, for anything you choose yourself.",
		),
		Paragraph("A page that translating would barely change, such as a list of icons or an API reference, can keep to some languages: PageLanguages names them, and the default is always one. Links to it from a page in another language go to its default address, and search engines and the sitemap hear only of the languages it has. FragmentLanguages does the same for a fragment."),
		CodeListing(translationsSomeLanguagesSnippet),
		Paragraph("A page's SpokenLanguages are the languages it is served in, and AddressIn is its address in each, for a menu that offers the page in another language. A link that names its language with hreflang is left as it is, and the router loads a page in another language whole, since every part of it changes. This site's menu at the top is one."),
		CodeListing(translationsSwitcherSnippet),
		Paragraph("Each page tells search engines where it is in every language, and which version suits a reader whose language the site does not speak. The sitemap lists every language, each entry with the others beside it."),
		CodeListing(translationsHeadSnippet),
		Callout("One address per language",
			Text("A page's language comes from its address alone, never from the browser, so each address always shows the same page and search engines can list every language. Match picks the language a reader asks for in an Accept-Language header, for a page that offers to switch."),
		),

		Subheading("Checking translations"),
		Paragraph("A translation may leave messages out while it is written. Once it should be whole, a test can say so: the catalog lists its languages, and what each one lacks."),
		CodeListing(translationsTestSnippet),

		Subheading("Every language"),
		Paragraph("What gomix knows of languages comes from the Unicode CLDR, so any BCP 47 tag works: its plural rules, generated from the CLDR's own release, and, through the golang.org/x/text module, its writing direction, taken from its script, and its Name, its name in itself for a language picker. Parse writes a tag the standard way, so zh-tw becomes zh-TW and the old tag in becomes id, and Match takes the CLDR's view of which languages are close, so a reader asking for zh-TW gets zh-Hant."),
		Paragraph("Forty languages have constants, the ones gomix's own components speak: English, Indonesian, Malay, Javanese, Chinese in simplified and traditional script, Japanese, Korean, Vietnamese, Thai, Filipino, Hindi, Bengali, Urdu, Tamil, Telugu, Marathi, Arabic, Hebrew, Persian, Turkish, Russian, Ukrainian, Polish, Czech, German, Dutch, French, Spanish, Portuguese for Brazil and Portugal, Italian, Swedish, Danish, Norwegian, Finnish, Greek, Romanian, Hungarian and Swahili."),

		Subheading("Code samples from files"),
		Paragraph("These are this guide's code samples, kept in files:"),
		CodeListing(SourceFile(guideQuotedSources, "translations_snippets.go")),
	)
}
