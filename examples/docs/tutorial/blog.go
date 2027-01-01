package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   11,
		Slug:    "blog",
		Title:   "Build a blog",
		Summary: "Pages, a shared layout, a route per post and a static build.",
		Content: blogTutorial,
	})
}

func blogTutorial() IsComponent {
	return Content(
		Headline("Build a blog"),
		Lead("Field Notes is a small blog: a home page that lists the posts, a page for each post, an about page, and one layout around them all. At the end it is written out as a static site that any web host can serve."),
		Paragraph("The finished code is the module examples/tutorials/blog in the repository. Each step below shows the file it adds, exactly as it is there."),

		Subheading("1. Start a module"),
		Paragraph("A gomix app is an ordinary Go module. The blog keeps its pages in a library package at the module root, named blog, and a small program in cmd/blog that runs them; the library can then be imported elsewhere, as this documentation does to quote it."),
		CodeListing(newModuleCommands),
		Paragraph("Write gomix code without package names in front: the alias command writes alias.go, which brings every gomix name into the package. The go:generate line in doc.go runs it."),
		CodeListing(SourceFile(BlogSource, "doc.go")),

		Subheading("2. Describe a post"),
		Paragraph("A post is plain data: the slug that ends its address, a title, a date, a summary and the paragraphs of its body."),
		CodeListing(SourceExcerpt(BlogSource, "post.go", "Post")),
		Paragraph("The posts themselves live in a slice, newest first, with a function that finds one by its slug. A real blog might read them from Markdown files or a database; the pages would not change."),
		CodeListing(SourceExcerpt(BlogSource, "posts.go", "findPost")),

		Subheading("3. Keep the styles together"),
		Paragraph("Each style is a list of utilities, kept in one file and spread into Style where it is used. The colours are semantic tokens such as TokenSurface and TokenInkSoft, so the blog follows the reader's light or dark scheme without any extra work."),
		CodeListing(SourceExcerpt(BlogSource, "style.go", "pageStyle")),

		Subheading("4. Share a layout"),
		Paragraph("Every page has the same header, navigation and footer. A layout is a component with a Slot in it: each page is rendered into the slot."),
		CodeListing(SourceExcerpt(BlogSource, "layout.go", "layout")),

		Subheading("5. List the posts"),
		Paragraph("A page component receives the page being rendered and returns what goes into the layout's slot. The home page builds a card for each post; PostCard is exported so other code can show a post the same way. Each card links to its post through PostRoute, which step 6 declares."),
		CodeListing(SourceExcerpt(BlogSource, "home.go", "home")),
		CodeListing(SourceExcerpt(BlogSource, "home.go", "PostCard")),
		Paragraph("Here is a card, rendered live from the tutorial's code:"),
		preview(BlogPostCard(BlogPost{
			Slug:      "a-week-of-bread",
			Title:     "A week of bread",
			Published: "28 February 2026",
			Summary:   "One starter, seven loaves, and what each day taught me.",
		})),

		Subheading("6. A page for every post"),
		Paragraph("One route serves every post. Its path has a variable, {slug}, and PostAddress is the struct that holds it: the route tag ties the field to the variable. NewRoute checks the two match as the program starts, and from then on every link, static page and request goes through PostAddress, so a misspelled field fails to compile instead of making a broken link."),
		CodeListing(SourceExcerpt(BlogSource, "post_route.go", "PostAddress")),
		CodeListing(SourceExcerpt(BlogSource, "post_route.go", "PostRoute")),
		Paragraph("The post page reads its address back from the request with Address, and finds the post by its slug."),
		CodeListing(SourceExcerpt(BlogSource, "post_page.go", "postPage")),

		Subheading("7. Route the pages"),
		Paragraph("Routes gathers the blog's web parameters: the title template, the layout and a PageAt for each address, with PostRoute.Path() for the posts. A server can answer any slug, but a static build has to know which pages to write, so PostRoute.Generate lists the address of every post. The page title is a template too: {slug} is replaced with the slug of the post being written."),
		CodeListing(SourceExcerpt(BlogSource, "routes.go", "Routes")),
		CodeListing(SourceExcerpt(BlogSource, "post_route.go", "postAddresses")),

		Subheading("8. Run it"),
		Paragraph("The program passes the routes to Web and either serves the blog or, with -ssg, writes it as static files."),
		CodeListing(SourceFile(BlogSource, "cmd/blog/main.go")),
		Paragraph("Generate the aliases in both packages once, and again whenever you add a package:"),
		CodeListing(aliasCommands),
		CodeListing(blogRunCommands),
		Paragraph("The static build writes an index.html for the home page, the about page and every post, plus a 404 page. Upload the dist folder to any static host."),
	)
}
