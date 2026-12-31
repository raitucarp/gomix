package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   0,
		Title:   "Overview",
		Summary: "Bring a library into an app: scripts, stylesheets and typed Go for its attributes.",
		Content: overview,
	})
}

func overview() IsComponent {
	return Content(
		Headline("Addons"),
		Lead("An addon brings a library into a gomix app: it loads the library's script or stylesheet, and gives you Go functions for the attributes the library reads."),
		Paragraph("Install addons with WebAddons in Web. Each addon is an app parameter: it records its name on the app and adds its scripts or stylesheets to every page."),
		CodeListing(installSnippet),
		Subheading("The addons"),
		addonGallery(),
		Subheading("Modules and aliases"),
		Paragraph("htmx, hyperscript and modern-normalize ship inside the gomix module. Every other addon is a module of its own, so an app only downloads the libraries it uses: add it to your module first."),
		CodeListing(getModulesSnippet),
		Paragraph("Include each addon in your package's alias file, so you write AlpineCore and HtmxAddon without package names. The alias tool prefixes each addon's names: Alpine, Htmx, HyperScript, GoogleFont and ModernNormalize."),
		CodeListing(aliasIncludeSnippet),
		Subheading("One page only"),
		Paragraph("WebAddons loads an addon on every page. When one page alone needs a library, load it from that page's content with a script or link element instead. The htmx, hyperscript, Google Fonts and Alpine plugin examples of this site do that."),
		CodeListing(pageScriptSnippet),
		Note("This site installs modern-normalize and Alpine.js for every page; the components need Alpine.js."),
	)
}
