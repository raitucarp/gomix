package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   6,
		Slug:    "interactive",
		Title:   "Interactive elements",
		Summary: "Disclosures, popovers, dialogs and templates that work with no script.",
		Content: interactivePage,
	})
}

func interactivePage() IsComponent {
	return Content(
		Headline("Interactive elements"),
		Lead("Some elements open, close and show things on their own, with no script at all."),
		Paragraph("Details and Summary make a disclosure that opens and closes with no script; a shared Name opens one at a time. Popover on any element, with PopoverTarget on a button, makes a popover the browser shows, places on top and dismisses. Template holds markup the browser parses but does not show, for a script to copy; the Alpine.js addon repeats one for each item of a list."),
		Example("Disclosure and popover", interactiveElements),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
