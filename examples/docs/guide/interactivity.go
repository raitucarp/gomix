package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   11,
		Slug:    "interactivity",
		Title:   "Interactivity with Alpine.js",
		Summary: "Add state and behaviour from Go, with the behaviour in JavaScript files.",
		Content: interactivity,
	})
}

func interactivity() IsComponent {
	return Content(
		Headline("Interactivity with Alpine.js"),
		Lead("Open a panel, count, search as you type, share state between parts of a page: Alpine.js does it with HTML attributes, and gomix writes those attributes from Go."),
		Paragraph("Keep each language in its own file. A JavaScript file defines what happens; Go names it and wires it to elements. Neither ends up inside the other's strings, and the Go compiler checks every name you use twice."),
		Subheading("1. Load Alpine.js and your behaviour"),
		Paragraph("The components already need Alpine.js, so Use loads it. Put your behaviour in a directory of JavaScript files and register it with AlpineGlobalsEmbed:"),
		CodeListing(interactivityInstallSnippet),
		Paragraph("Each file in data defines a function named like the file, returning the component's state and methods; each file in store defines a variable. Names are global to the page, so prefix them. This guide's files:"),
		CodeListing(interactivityTreeSnippet),
		Subheading("2. Name the behaviour in Go"),
		Paragraph("Give every data object, piece of state and method a Go constant. A typo becomes a compile error instead of a component that silently does nothing:"),
		CodeListing(SourceExcerpt(interactivityQuotedSources, "interactivity_names.go", "disclosureData")),
		Subheading("3. A disclosure"),
		Paragraph("The disclosure's file holds its state and two methods:"),
		CodeListing(SourceFile(interactivityFiles, "interactivity/data/guideDisclosure.js")),
		Paragraph("Data puts the object on the outer element; On runs toggle on a click; Bind keeps aria-expanded in step with open, which screen readers announce and the button's recipe styles; Show and Transition show the panel; Cloak keeps it hidden until Alpine starts."),
		Example("A disclosure that closes on Escape or a click outside", disclosurePanel),
		Subheading("4. A counter with limits"),
		Paragraph("Getters in the data object turn state into the answers the page needs, such as whether the quantity is at its maximum. Bind a disabled attribute to them:"),
		CodeListing(SourceFile(interactivityFiles, "interactivity/data/guideStepper.js")),
		Example("A stepper that stops at its limits", quantityStepper),
		Subheading("5. Share state with a store"),
		Paragraph("Components on one page do not see each other's data. Put what they share in a store, and give each component getters and methods that use it:"),
		CodeListing(SourceFile(interactivityFiles, "interactivity/store/guideNotifications.js")),
		CodeListing(SourceFile(interactivityFiles, "interactivity/data/guideInbox.js")),
		Paragraph("The bell and the inbox below are separate components, each built by its own function; the store keeps them in step:"),
		Example("A bell and an inbox sharing one store", sharedNotifications),
		Subheading("6. Events and modifiers"),
		Paragraph("OnEvent takes an event with modifiers. Debounce waits until typing pauses; Key with Prevent catches Enter before it submits a form; Outside and Window, used in the disclosure, listen beyond the element."),
		Example("Search as you type, or on Enter", debouncedSearch),
		Subheading("Checklist"),
		Bullets(
			"Behaviour in a .js file named like its data object, store or bind object.",
			"A prefix on every name, unique across the app.",
			"A Go constant for every name an element uses.",
			"Bind ARIA attributes to state, and let recipes style the states.",
			"Cloak on anything hidden at first, so it does not flash before Alpine starts.",
		),
		RelatedLinks(
			RelatedLink{Title: "Alpine.js addon: every directive and plugin", Path: "/addons/alpinejs"},
			RelatedLink{Title: "htmx fragments: fetch HTML instead of building it in the browser", Path: "/guides/htmx"},
		),
	)
}
