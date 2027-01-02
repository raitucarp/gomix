package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   13,
		Slug:    "typed-routes",
		Title:   "Typed routes",
		Summary: "Declare a route's address as a struct, so links, static pages and requests are checked by the compiler.",
		Content: typedRoutes,
	})
}

func typedRoutes() IsComponent {
	return Content(
		Headline("Typed routes"),
		Lead("A route with variables, such as /posts/{slug}, is a promise every link to it has to keep. A typed route writes the promise down as a struct, so a link with a misspelled or missing variable fails to compile instead of leading nowhere."),

		Subheading("Declare a route"),
		Paragraph("An address struct holds the route's variables. A field tagged route fills the variable of that name in the path. NewRoute pairs the struct with the path, and Path gives the path back for PageAt."),
		CodeListing(routesDeclareSnippet),

		Subheading("Link to it"),
		Paragraph("Link writes a link to the page at an address, and Href writes the address alone, for places that need a URL, such as an htmx request. This guide declares a route for the guides of this site, and links to one of them:"),
		Example("A link from an address", linkFromAnAddress),

		Subheading("Query strings"),
		Paragraph("A field tagged query is a parameter of the query string, in the same struct. A field that holds its zero value is left out of the address, so defaults do not clutter it, and a slice gives its parameter once for each item."),
		CodeListing(routesQuerySnippet),
		Example("Addresses with query strings", addressesWithQueries),

		Subheading("Read the address back"),
		Paragraph("Address reads the address of the page being rendered from its request: the path's variables and the query string. A missing query parameter leaves its field at its zero value; a value that does not fit its field, such as page=two for an int, is an error to answer."),
		CodeListing(routesReadSnippet),
		Paragraph("Fragments have a request too, so Address reads theirs the same way."),

		Subheading("Send the reader on"),
		Paragraph("A page's component can return page.Redirect in place of its content, with an address that Href writes. It answers with 303 See Other, the way to answer a form: the browser gets the new address rather than posting again, so a reload or the back button does not send the form twice. Temporary and Permanent answer with 307 and 308 instead, for a page that has moved, and SeeOther names the default."),
		CodeListing(routesRedirectSnippet),
		Bullets(
			"On a page in another language than the default, a path in the site leads to the same language, as the page's links do.",
			"htmx would follow a redirect itself and swap the page it lands on in, so a request from htmx is told where to go with the HX-Redirect header, and the whole browser goes there. WithoutReload answers it with HX-Location instead, and htmx swaps the new page in as a boosted link does.",
			"The page shows a link to the address, for a client that does not follow redirects.",
		),

		Subheading("Static pages"),
		Paragraph("A static build has to know which addresses exist. Generate lists them from addresses, as StaticGenerationPath does from paths, and writes a page for each. A file has no query string, so only the path of each address counts."),
		CodeListing(routesGenerateSnippet),
		ExternalLink("See it in the blog tutorial", "/tutorials/blog"),

		Subheading("Fragments"),
		Paragraph("A route types a fragment's address as well. FragmentPath gives FragmentAt the route's pattern, Address reads the address from the fragment's request, and GenerateFragments lists the fragments a static build writes, as Generate does for pages."),
		CodeListing(routesFragmentsSnippet),

		Subheading("What an address can hold"),
		Bullets(
			"Strings, bools and numbers of every size.",
			"Any type that writes and reads itself as text, such as time.Time or netip.Addr.",
			"In the query string, slices of those, given once per item.",
			"A variable with a pattern of its own, such as {file:.+}, keeps the slashes of its value.",
		),

		Subheading("How paths are matched"),
		Paragraph("Pages, fragments, files and the API share one server, which matches each request to the most specific path: /posts/new wins over /posts/{slug}, and an operation for GET wins over a page at the same path, which still takes the forms posted to it. A variable matches one segment of the path."),
		Bullets(
			"A variable with a pattern of its own, such as {number:[0-9]+}, matches a segment the pattern matches whole; any other segment is not found.",
			"A last variable {file:.+} takes the rest of the path, slashes and all, so it ends the path.",
			"A page answers at its path as declared, with a trailing slash or without, and sends a browser that asks for the other form there, as static hosts do.",
		),

		Subheading("A route that does not fit"),
		Paragraph("Go cannot check a struct against a string as it compiles, so NewRoute checks it as the program starts: every variable of the path needs a field, every field tagged route a variable, and every exported field a tag. A route declared at package level stops the program with the reason before it serves a page."),
		CodeListing(routesMismatchSnippet),
	)
}
