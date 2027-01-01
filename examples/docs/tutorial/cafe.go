package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   26,
		Slug:    "multilingual",
		Title:   "Build a multilingual site",
		Summary: "A café's pages in English, Indonesian and Japanese: typed messages, plurals, prices in each language's own style, and a language switcher.",
		Icon:    func() IsComponent { return LuLanguages() },
		Content: cafeTutorial,
	})
}

func cafeTutorial() IsComponent {
	return Content(
		Headline("Build a multilingual site"),
		Lead("Warung Pagi serves breakfast in Yogyakarta to neighbours and to visitors. Its site speaks English, Indonesian and Japanese: each page at its own address in each language, every word from a catalog, numbers written the way each language writes them, and a switcher to move between them."),
		Paragraph("The finished code is the module examples/tutorials/cafe. Its doc.go runs two generators: gomix messages, which turns the catalog into Go, and the aliases, which include i18n for the language names."),
		CodeListing(SourceFile(CafeSource, "doc.go")),

		Subheading("1. Write the words once per language"),
		Paragraph("A catalog is a folder with a JSON file per language, named by its tag. English is the source, with every message. A placeholder such as {opens} takes text, and {count:number} takes a number; a message with a count may give a form for each plural category the language has. English has one and other; Indonesian and Japanese use one form for every count."),
		CodeListing(SourceFile(CafeSource, "messages/en.json")),
		CodeListing(SourceFile(CafeSource, "messages/id.json")),
		Paragraph("The Japanese file puts the price after the number, so the message, not the code, decides where the currency goes."),
		CodeListing(SourceFile(CafeSource, "messages/ja.json")),
		Paragraph("gomix messages checks every file, then writes messages.go: a method on Messages for each message, taking its placeholders as parameters. Messages.EveryDay(\"06:00\", \"14:00\") compiles; a misspelt message or a missing argument does not."),

		Subheading("2. Name the languages"),
		Paragraph("The first language is the default: its pages keep their paths. The others are served under their tag, /id/menu/ and /ja/menu/."),
		CodeListing(SourceFile(CafeSource, "languages.go")),
		Paragraph("SiteLanguages serves every page in each of them, with lang and dir set on the page, and links to every version in its head for search engines. Sitemap lists them all at the SiteAddress, and a static build writes them all."),
		CodeListing(SourceExcerpt(CafeSource, "routes.go", "Routes")),

		Subheading("3. Keep phrases, not strings"),
		Paragraph("The menu holds phrases: a message with its arguments, in no language yet. Each page says them in its own language as it renders, so the HTML it sends is already translated and needs no script."),
		CodeListing(SourceFile(CafeSource, "dish.go")),
		Paragraph("A number's separators differ too: 28,000 in English, 28.000 in Indonesian. The page knows its language, so price formats the number with golang.org/x/text for that language, then puts it in the language's message."),
		CodeListing(SourceExcerpt(CafeSource, "price.go", "price")),
		CodeListing(SourceExcerpt(CafeSource, "menu_page.go", "DishCard")),
		Paragraph("Here is the same dish in each language, each card marked with its language:"),
		preview(CafeSampleDishes()),

		Subheading("4. Write links once"),
		Paragraph("The header links to the pages by their English paths. On a page in another language, gomix points every path in the site at that language: on /id/menu/, the link to /menu/ goes to /id/menu/. Nothing in the code knows which language it is in."),
		CodeListing(SourceFile(CafeSource, "site_header.go")),
		Paragraph("The home page says how many dishes there are with DishesToday, which picks the plural form the page's language uses, and its button to the menu is a plain link to /menu/."),
		CodeListing(SourceExcerpt(CafeSource, "home_page.go", "homePage")),

		Subheading("5. Switch languages"),
		Paragraph("A switcher links to the page being shown in every language. AddressIn gives the page's address in a language, and each language's Name is its name in itself, so a reader finds their own language whatever the page's. Link's Language sets hreflang and lang on each link: a screen reader says its name in that language, and the page leaves its address as written rather than pointing it at the page's own language."),
		CodeListing(SourceFile(CafeSource, "language_switcher.go")),
		Paragraph("The switcher on the Indonesian menu:"),
		preview(CafeSampleSwitcher()),
		Paragraph("Because the switcher needs the page, each page writes the header itself, and the layout is only the frame."),
		CodeListing(SourceFile(CafeSource, "layout.go")),

		Subheading("6. Run it, or build it"),
		CodeListing(SourceFile(CafeSource, "cmd/cafe/main.go")),
		CodeListing(cafeRunCommands),
		Paragraph("Open /id/menu/ and /ja/ and follow the links: each stays in its language until you pick another in the switcher. The static build writes every page in every language, with the sitemap beside them."),
	)
}
