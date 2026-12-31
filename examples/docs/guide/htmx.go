package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   12,
		Slug:    "htmx",
		Title:   "htmx fragments",
		Summary: "Fetch HTML from the server, or another page, and swap it in.",
		Content: htmxGuide,
	})
}

func htmxGuide() IsComponent {
	return Content(
		Script().Src(htmxScript),
		Headline("htmx fragments"),
		Lead("Some content is better built on the server: the next page of a list, search results, a panel that refreshes. htmx fetches HTML when something happens and swaps it into the page; gomix serves that HTML as fragments."),
		Paragraph("Reach for Alpine.js when the browser has all it needs, such as opening a panel; reach for htmx when the answer is on the server."),
		Subheading("1. Load htmx"),
		Paragraph("HtmxAddon loads htmx on every page. This guide loads it on its own page only, with a script element in its content."),
		CodeListing(htmxLoadSnippet),
		Subheading("2. Serve a fragment"),
		Paragraph("FragmentAt serves a component on its own, without the layout and page around it. FragmentComponent builds the component from the request, so it can read query parameters and form values."),
		CodeListing(htmxServerSnippet),
		Paragraph("A fragment answers only requests from htmx, which send the HX-Request header; any other request gets a 404. A static build writes fragments too, each at its own path, so htmx can load them from the files."),
		Subheading("3. Point an element at it"),
		Paragraph("Htmx gives an element hx-get, the address to fetch, and hx-target, where the answer goes; the target this means the element itself. Set the other attributes with AddAttribute: hx-swap says how the answer goes in, hx-trigger which event sends the request, hx-select which part of the answer to keep."),
		CodeListing(htmxAttributesSnippet),
		Subheading("4. On a static site"),
		Paragraph("Without a server, fetch another page of the site and keep only the part you need with hx-select. The Load more button below fetches a page of this site, picks its list by id, and replaces itself with it. ignoreTitle in hx-swap keeps the fetched page's title out of this one."),
		Example("Load more from another page", loadMore),
		RelatedLinks(RelatedLink{Title: "Open the fetched page", Path: htmxMorePath}),
		Paragraph("Register such a page with RegisterSubpage, or any page of your own, so it is generated and served but not listed in the navigation."),
		Subheading("5. Style what arrives"),
		Paragraph("A fragment brings its own styles: it is led by a style element with the styles of the components it renders and its utility styles, so it looks the same wherever it is swapped in."),
		Paragraph("A part picked from another page with hx-select does not. That page collected its styles into its own stylesheet, which stays behind: the part keeps its classes, but this page may have no rules for them. So style picked content with recipes, or classes, that the receiving page already uses. The fetched list above uses the same recipe part as the three items already on this page, so its CSS is here before the list arrives:"),
		CodeListing(SourceExcerpt(interactivityQuotedSources, "interactive_recipe.go", "interactiveRecipe")),
		Bullets(
			"Put the recipe part on content the page shows before the swap, as the first three items here do.",
			"Avoid one-off utility styles in a part you pick from another page; they live in that page's stylesheet, not in this one.",
			"A state a recipe styles, such as disabled or expanded, keeps working on swapped content.",
		),
		RelatedLinks(
			RelatedLink{Title: "htmx addon", Path: "/addons/htmx"},
			RelatedLink{Title: "Tutorial: a dashboard that refreshes a panel from the server", Path: "/tutorials/dashboard"},
			RelatedLink{Title: "Recipes", Path: "/guides/recipes"},
		),
	)
}
