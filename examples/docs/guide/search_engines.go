package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   15,
		Slug:    "search-engines",
		Title:   "Search engines and link previews",
		Summary: "Canonical addresses, previews, structured data, a sitemap, robots, a feed, llms.txt and a card for every page.",
		Content: searchEngines,
	})
}

func searchEngines() IsComponent {
	return Content(
		Headline("Search engines and link previews"),
		Lead("Give an app the address it is published at, and every page tells search engines and chat apps what it is. A few more parameters add a sitemap, a robots file, a feed, an index for language models and a picture for every page."),

		Subheading("The site's address"),
		Paragraph("SiteAddress names where the site lives. With it, each page names its one canonical address, so a search engine counts the page once however it was reached. Each page also describes itself in Open Graph and Twitter card tags, which link previews in chat apps and social sites read. The title, description and picture come from what the page already has."),
		CodeListing(searchSiteSnippet),
		Paragraph("The rye page of that app starts its head like this. The canonical address ends in a slash, as a static build writes the page, so the address a reader sees and the one search engines keep are the same."),
		CodeListing(searchHeadSnippet),
		Bullets(
			"A page previews as an article once it has a date, and as a website without one.",
			"Search results may show the page's pictures large, which max-image-preview:large allows.",
			"The missing page says noindex and names no canonical address, so it never shows up in results.",
		),

		Subheading("Each page"),
		Paragraph("PageModified dates a page; PageNoIndex keeps it out of results and the sitemap. PageStructuredData adds facts about the page in the schema.org vocabulary, as JSON-LD. The schema package has the types search engines still read, as Go structs: a field cannot be misspelt, and an empty one is left out."),
		CodeListing(searchPageSnippet),
		Paragraph("BreadcrumbList shows the way down to the page in place of its address. On the home page, WebSite gives the name search results show for the whole site."),
		CodeListing(searchHomeSnippet),
		Callout("Dates must be true",
			Text("Search engines trust a sitemap's dates only while they keep matching the pages. A date that changes on every build teaches them to ignore it. Leave PageModified out rather than guess."),
		),

		Subheading("Sitemap, robots and feed"),
		Paragraph("Sitemap lists every page search engines may show, with its date when it has one. Robots writes the robots file and points to the sitemap. RobotsDisallowFragments keeps crawlers away from fragments, which are parts of pages with no head of their own; each is kept out by the shortest path that holds it and no page. Feed serves an Atom feed and links it from every page, so feed readers find it."),
		CodeListing(searchFilesSnippet),
		Paragraph("Each is a generated file: served by the app, and written by a static build like a page. GeneratedFile serves one of your own the same way."),

		Subheading("An index for language models"),
		Paragraph("LanguageModelIndex serves /llms.txt, the Markdown index the llms.txt proposal describes: the site's title, a summary, the details a model most needs, and the pages in sections, each with what it holds. A section titled Optional holds pages a model may skip when it needs a shorter context."),
		CodeListing(searchLanguageModelsSnippet),
		Paragraph("This site serves one, with every page under its section."),
		CodeListing(searchGeneratedSnippet),

		Subheading("A card for every page"),
		Paragraph("PageCards draws a preview picture for every page search engines may show and that has none of its own, at the page's path inside a folder: /cards/guides/themes.jpg. It names the picture in the page's head, and a static build writes them all. The socialcard addon draws the card: a section above the title, the description, the site's name, and a picture beside them, set in the Go fonts so every machine draws the same card."),
		CodeListing(searchCardsSnippet),
		Paragraph("Every page of this site has one, with its own picture."),

		Subheading("Dates from git"),
		Paragraph("This site dates each page by the last commit that changed its file. The deploy workflow must check out the whole history for that; a shallow copy would date every file by its last commit, so the site then gives no dates at all."),
		CodeListing(searchWorkflowSnippet),

		Subheading("What is left out"),
		Paragraph("Search engines stopped showing several rich results: frequently asked questions, how-to steps and the sitelinks search box. Sitemaps' priority and change frequency are ignored. gomix writes none of these."),

		Subheading("Code samples from files"),
		Paragraph("These are this guide's code samples, kept in files:"),
		CodeListing(SourceFile(guideQuotedSources, "search_engines_snippets.go")),
	)
}
