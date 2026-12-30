package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   3,
		Slug:    "hyperscript",
		Title:   "hyperscript",
		Summary: "Event handlers written as hyperscript, built from Go values.",
		Icon:    AddonIcon("hyperscript"),
		Content: hyperscriptPage,
	})
}

func hyperscriptPage() IsComponent {
	return Content(
		Script().Src(hyperscriptScript),
		Headline("hyperscript"),
		Lead("hyperscript reads event handlers from an element's underscore attribute, written in an English-like language. The addon builds those handlers from Go values."),
		Note("The hyperscript addon is being rewritten. This page documents the current API: one command per handler, and add as the only command."),
		Subheading("Install"),
		Paragraph("HyperScriptAddon loads a release of hyperscript on every page. hyperscript reads the underscore attributes of the elements on the page when it starts, and of elements added later, such as an htmx response."),
		CodeListing(hyperscriptInstallSnippet),
		Paragraph("It records HyperScriptAddonName on the app, for app.IsAddonActivated."),
		Note("This page alone loads hyperscript, with a script element in its content, so the rest of the site does not download it."),
		Subheading("Handlers"),
		Paragraph("HyperScriptOn starts a handler for an event, such as HyperScriptEventClick or HyperScriptEventInput, or HyperScriptEventCustom for any name. Command gives it what to do; HyperScriptString turns it into the text you put in the element's underscore attribute with AddAttribute."),
		Paragraph("HyperScriptAdd adds a class (HyperScriptClass), an attribute (HyperScriptAttribute and one of its methods) or styles (HyperScriptCSSObject). To chooses another element, by id (HyperScriptId), by tag (HyperScriptElement) or the body (HyperScriptDocumentBody); without To, the element itself."),
		Example("Add an attribute to the element itself", hyperscriptDisable),
		Example("Add an attribute to another element", hyperscriptTarget),
		Paragraph("The examples add attributes rather than classes: the demo recipe already styles disabled and data-selected, so no CSS needs adding for a class the script invents."),
		Subheading("Counts and timing"),
		Paragraph("Count runs the handler only on the given occurrence of the event, or a range of them. DebouncedAt waits until the events pause; ThrottledAt runs at most once per interval. Times come from HyperScriptTimeMilliseconds and HyperScriptTimeSeconds."),
		Example("Run on the third click", hyperscriptCount),
		Example("Debounce typing", hyperscriptDebounce),
		Subheading("Every function"),
		hyperscriptTable(),
		Note("Known gaps: an attribute method given a value treats it as the attribute's name, so an attribute with a value cannot be added; a CSS object's value is written as it is, not evaluated."),
	)
}
