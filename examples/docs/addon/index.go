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
		DataTable(
			[]string{"Addon", "Module", "What it does"},
			[]string{"Alpine.js", "addons/alpinejs", "Reactive state and behaviour written as HTML attributes."},
			[]string{"htmx", "addons/htmx (in the gomix module)", "Fetch HTML from the server and swap it into the page, with every attribute typed."},
			[]string{"hyperscript", "addons/hyperscript (in the gomix module)", "Event handlers written as English-like scripts."},
			[]string{"Google Fonts", "addons/google-fonts", "Load any of 1,899 font families and apply them as styles."},
			[]string{"modern-normalize", "addons/modern-normalize (in the gomix module)", "Even out browser defaults before any other style."},
		),
		pageLinks(
			pageLink{"Alpine.js: directives, data objects, stores and plugins", "/addons/alpinejs"},
			pageLink{"htmx: requests, targets, swaps, triggers and fragments", "/addons/htmx"},
			pageLink{"hyperscript: event handlers", "/addons/hyperscript"},
			pageLink{"Google Fonts: loading, styles and the catalogue", "/addons/google-fonts"},
			pageLink{"modern-normalize: the reset stylesheet", "/addons/modern-normalize"},
		),
		Subheading("Modules and aliases"),
		Paragraph("Alpine.js and Google Fonts are modules of their own; add them to your module first. The other addons ship inside the gomix module."),
		CodeListing(getModulesSnippet),
		Paragraph("Include each addon in your package's alias file, so you write AlpineCore and HtmxAddon without package names. The alias tool prefixes each addon's names: Alpine, Htmx, HyperScript, GoogleFont and ModernNormalize."),
		CodeListing(aliasIncludeSnippet),
		Subheading("One page only"),
		Paragraph("WebAddons loads an addon on every page. When one page alone needs a library, load it from that page's content with a script or link element instead. The htmx, hyperscript, Google Fonts and Alpine plugin examples of this site do that."),
		CodeListing(pageScriptSnippet),
		Note("This site installs modern-normalize and Alpine.js for every page; the components need Alpine.js."),
	)
}
