package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   7,
		Slug:    "static-generation",
		Title:   "Static generation and deployment",
		Summary: "Write an app's pages to HTML files and publish them on any static host.",
		Content: staticGeneration,
	})
}

func staticGeneration() IsComponent {
	return Content(
		Headline("Static generation and deployment"),
		Lead("The same app that serves pages can write them to files. A static site needs no Go on the server: any host that serves files can publish it, for free on GitHub Pages."),

		Subheading("Static or Port"),
		Paragraph("How an app runs is one parameter of App. Port(8080) starts a web server that renders each page on every request. Static(\"./dist\") renders every page once, writes the files into that folder and exits. An app takes one or the other; giving both is an error."),
		Paragraph("Most apps want both: a server while writing, files for publishing. A command-line flag chooses, so the routes stay the same in both modes. This site is built that way."),
		CodeListing(staticMainSnippet),
		CodeListing(staticRunSnippet),

		Subheading("What gets written"),
		Paragraph("Every page becomes a folder with an index.html in it, so its address works without the .html ending on every static host: PageAt(\"/guides/theming\") becomes guides/theming/index.html. The not-found page becomes 404.html at the top, the file GitHub Pages, Netlify and Cloudflare Pages show for a missing address."),
		CodeListing(staticTreeSnippet),
		Bullets(
			"Each file is the page exactly as the server would send it: the markup, the theme's variables, the CSS of the page's styles and recipes inlined in its head, and its scripts.",
			"A page that answers with an error status is reported in the log and not written.",
			"Fragments are written too, each at its own path, so htmx can load them from the files. A fragment whose path has variables is written at the addresses FragmentStaticGenerationPath lists, or not at all.",
		),

		Subheading("Routes with parameters"),
		Paragraph("A route like /posts/{slug} matches any slug, so the generator cannot guess which pages exist. StaticGenerationPath lists them: the build renders each address through the route, as a request would, and writes one file per address. The server still answers any slug."),
		CodeListing(staticPathsSnippet),
		Paragraph("The list usually comes from the same data the page reads, such as every post's slug. A typed route lists addresses instead of paths, with Generate, so a static page and the links to it cannot disagree. The blog tutorial builds its list this way."),
		ExternalLink("Read the typed routes guide", "/guides/typed-routes"),
		ExternalLink("Read the blog tutorial", "/tutorials/blog"),

		Subheading("Assets and scripts"),
		Paragraph("A static build writes HTML and nothing else. Styles need no extra files, because each page carries its own CSS. Addons such as Alpine.js, htmx and Google Fonts load their scripts and stylesheets from a CDN, so they work on any host as they are. Files of your own, such as images, a favicon or a downloadable file, are not copied: put them in the output folder yourself, after the build, or host them elsewhere and link to them."),

		Subheading("Deploying to GitHub Pages"),
		Paragraph("GitHub Pages publishes a folder that a workflow uploads. The workflow builds the site with -ssg on every push to the main branch and hands the folder to the Pages deployment. Turn it on under the repository's Settings, Pages, with GitHub Actions as the source."),
		CodeListing(staticWorkflowSnippet),
		Paragraph("A custom domain needs two things. The CNAME file in the published folder names the domain, which is why the workflow writes it after the build. At your DNS provider, a CNAME record points the domain at your github.io address; then enter the domain in the Pages settings and turn on HTTPS."),
		CodeListing(staticDomainSnippet),
		Paragraph("This site is published by exactly this workflow, from the repository's .github/workflows/pages.yml. A repository with several Go modules, like gomix itself, creates a Go workspace first so the site builds against the framework sources of the same commit."),

		Subheading("Other static hosts"),
		Paragraph("Any host that serves a folder works. Hosts that build for you need the build command and the folder; Go must be available in their build image. Without a build service, build on your machine or in CI and copy the folder."),
		CodeListing(staticHostsSnippet),

		Subheading("Code samples from files"),
		Paragraph("Pages that show code, like this one, keep that code in files rather than in Go strings, and embed them. The files stay readable and checkable on their own, and the page shows them unchanged. These are this guide's:"),
		CodeListing(SourceFile(guideQuotedSources, "static_snippets.go")),
	)
}
