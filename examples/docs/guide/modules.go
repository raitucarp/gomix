package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   25,
		Slug:    "modules",
		Title:   "Modules",
		Summary: "Addons that ship routes, pages, assets, scripts and lifecycle hooks as one unit, installed once with what they require.",
		Content: modules,
	})
}

func modules() IsComponent {
	return Content(
		Headline("Modules"),
		Lead("A module is an addon shipped as one unit: the pages, operations, routes, assets, scripts, middleware and lifecycle hooks it brings, installed together, and once, however many times the app or other modules ask for it."),

		Subheading("Writing a module"),
		Paragraph("A Module names itself and installs through a ModuleInstaller. Use takes what App and Web take, such as RestAPI, PageAt or JavaScripts; Route, Middleware, Assets, OnServerStart and OnServerShutdown add the rest; Require installs the modules it needs first, and Has asks whether the app has a module or addon already."),
		CodeListing(modulesDefineSnippet),
		Bullets(
			"A module's components need no installing: a page that draws them brings their styles and scripts.",
			"An option of a page or an operation, such as PageTitle, belongs inside the PageAt or RestAPI it is for, and Use turns it away.",
		),

		Subheading("Installing modules"),
		Paragraph("Modules installs each module, after the modules it requires, once by its name."),
		CodeListing(modulesAppSnippet),
		Paragraph("NewModule makes a module of a name and a function, for one with nothing to keep."),
		CodeListing(modulesFunctionSnippet),
	)
}
