package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   31,
		Slug:    "docs-site",
		Title:   "Build and deploy a documentation site",
		Summary: "A handbook written in Markdown files, a sidebar and links from page to page, a static build, and a workflow that publishes it with GitHub Pages.",
		Icon:    func() IsComponent { return LuBookOpen() },
		Content: handbookTutorial,
	})
}

func handbookTutorial() IsComponent {
	return Content(
		Headline("Build and deploy a documentation site"),
		Lead("Kettle is a small command-line tool, and its handbook should be easy to write and cheap to host. The pages are Markdown files; gomix turns them into a site with a sidebar and links from page to page, writes it as static files, and GitHub publishes it on every push."),
		Paragraph("The finished code is the module examples/tutorials/handbook. The Markdown addon is a module of its own, so the handbook's go.mod requires it, and its doc.go includes it."),
		CodeListing(SourceFile(HandbookSource, "doc.go")),

		Subheading("1. Write the pages in Markdown"),
		Paragraph("Each page is a Markdown file in content/, linking to the others by their paths:"),
		CodeListing(SourceFile(HandbookSource, "content/install.md")),
		Paragraph("The files are embedded, so the program carries them. A chapter is a slug, which names both its file and its address, a title and the part it belongs to; the list gives the reading order, and adding a page is a file and a line."),
		CodeListing(SourceFile(HandbookSource, "chapter.go")),

		Subheading("2. Render a chapter"),
		Paragraph("Markdown renders the source as gomix elements in the theme's prose style. FlavourGitHub adds tables and task lists, HeadingIds gives each heading an id to link to, and CodeBlocks shows fenced code with gomix's code block, coloured for its language, with a button to copy it."),
		CodeListing(SourceFile(HandbookSource, "chapter_page.go")),
		preview(HandbookSampleChapter()),

		Subheading("3. Find your way"),
		Paragraph("The sidebar lists every chapter under its part and marks the one being read with Current, which sets aria-current. It is a navigation landmark with a heading that only screen readers hear."),
		CodeListing(SourceExcerpt(HandbookSource, "sidebar.go", "Sidebar")),
		preview(HandbookSampleSidebar()),
		Paragraph("The pager links the chapters before and after, so the handbook reads like a book."),
		CodeListing(SourceExcerpt(HandbookSource, "pager.go", "Pager")),

		Subheading("4. A page for every chapter"),
		Paragraph("Routes makes a page for each chapter from the list, and a not-found page that the static build writes as 404.html, which GitHub Pages shows for any address it cannot find."),
		CodeListing(SourceExcerpt(HandbookSource, "routes.go", "Routes")),
		CodeListing(SourceExcerpt(HandbookSource, "not_found_page.go", "notFoundPage")),
		Paragraph("A test renders every chapter and checks that every link between pages lands on one, so a renamed file cannot leave a dead link behind."),

		Subheading("5. Build it"),
		CodeListing(SourceFile(HandbookSource, "cmd/handbook/main.go")),
		CodeListing(handbookRunCommands),
		Paragraph("The static build writes a folder of plain files: index.html for each chapter at its path, 404.html, and the sitemap. Any static host serves them."),

		Subheading("6. Deploy with GitHub Pages"),
		Paragraph("In the handbook's repository, turn on Pages with GitHub Actions as its source, and add this workflow as .github/workflows/pages.yml. On every push to main it builds the site and publishes the dist folder."),
		CodeListing(SourceFile(HandbookSource, "deploy/pages.yml")),
		Paragraph("The pages link to each other from the root of the site, such as /install/, so serve it from a domain of its own rather than a folder of github.io: the workflow writes the domain into a CNAME file, and the domain's DNS points at GitHub. This documentation is published the same way."),
	)
}
