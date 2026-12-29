package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   1,
		Slug:    "alpinejs",
		Title:   "Alpine.js",
		Summary: "Typed Alpine.js directives, with behaviour kept in JavaScript files.",
		Content: alpinePage,
	})
}

func alpinePage() IsComponent {
	return Content(
		Headline("Alpine.js"),
		Lead("Alpine.js adds state and behaviour to HTML through attributes. The addon writes those attributes from Go and loads the scripts that define the behaviour."),
		Paragraph("Go names things: a data object, a piece of state, a method, an event. What a method does is written in a JavaScript file next to your Go code, so neither language ends up inside the other's strings."),
		Subheading("Install"),
		Paragraph("AlpineCore loads Alpine.js; each plugin function loads one plugin. Plugins must come before the core, so they are ready when Alpine starts. AlpineGlobalsEmbed registers your data objects, stores and bind objects."),
		CodeListing(alpineInstallSnippet),
		Note("This site loads AlpineCore and the focus plugin through Use, which the components need. Every example below runs on it."),
		Subheading("Behaviour in JavaScript files"),
		Paragraph("Put one file per data object, store or bind object in a directory with data, store and bind folders. Each file defines a function or variable named like the file; AlpineGlobalsEmbed registers it under that name before Alpine starts."),
		CodeListing(alpineLayoutSnippet),
		CodeListing(alpineEmbedSnippet),
		Paragraph("Names are global to the page, so give them a prefix when several packages register their own. This page's are prefixed with addon. Here is the counter's data object:"),
		CodeListing(SourceFile(alpineFiles, "alpine/data/addonCounter.js")),
		Paragraph("Go refers to each name through a constant, so a typo is a compile error:"),
		CodeListing(SourceExcerpt(addonQuotedSources, "alpine_names.go", "counterData")),
		Subheading("Examples"),
		Paragraph("Alpine takes an element and returns a builder: each method writes one directive. Data names the data object; Text and Show name state; On and OnEvent name a method to run."),
		Example("Data, events and text", counter),
		Example("Two-way binding with Model", greeting),
		Paragraph("Bind ties an attribute to state. Here aria-expanded follows the open state, and the button's recipe restyles it when expanded. Transition fades the panel in and out; Cloak hides it until Alpine starts."),
		Example("Show, Bind and event modifiers", disclosure),
		Paragraph("For repeats a template element for each item of a list; Key tells Alpine which item is which."),
		Example("Lists with For", fruitList),
		Subheading("Stores"),
		Paragraph("A store is state shared by every component on the page. The two buttons and the count below are three separate components that read and change one store:"),
		CodeListing(SourceFile(alpineFiles, "alpine/store/addonCart.js")),
		Example("A store shared between components", sharedCart),
		Subheading("Bind objects"),
		Paragraph("A bind object is a set of directives under one name, for behaviour you put on many elements. BindObject applies it:"),
		CodeListing(SourceFile(alpineFiles, "alpine/bind/addonPressable.js")),
		Example("A toggle button from a bind object", pressable),
		Subheading("Events"),
		Paragraph("Event constructors (AlpineClick, AlpineKeydown, AlpineInput and more, or AlpineEventOf for any name) take modifiers as methods: Outside, Window, Document, Prevent, Stop, Once, Self, Passive, Capture, Key, Debounce and Throttle. Keys are constants such as AlpineKeyEscape and AlpineKeyEnter."),
		Example("Event names with modifiers", eventNames),
		Subheading("Directives"),
		alpineDirectiveTable(),
		Subheading("Plugin directives"),
		Paragraph("These directives need their plugin installed; this site loads only the focus plugin, so they are shown as code."),
		CodeListing(alpinePluginsSnippet),
		Note("Known gaps: Intersect's Threshold also writes the half modifier; Resize's AssignTo writes an expression Alpine cannot run; For needs an index name; Data marshals a value of a named string type to JSON, so pass a plain string to name a data object."),
	)
}
