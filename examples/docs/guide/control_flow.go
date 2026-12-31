package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   14,
		Slug:    "control-flow",
		Title:   "Control flow",
		Summary: "If, Each, Match and Repeat: choose and repeat components where a component goes.",
		Content: controlFlow,
	})
}

func controlFlow() IsComponent {
	return Content(
		Headline("Control flow"),
		Lead("A page is a Go value, so Go's if, for and switch already decide what it shows. But they cannot go inside a call such as Stack(...). If, Each, Match and Repeat can: each is a component that chooses or repeats others, and writes no element of its own."),

		Subheading("If, IfElse and When"),
		Paragraph("If is a component when its condition holds, and nothing otherwise. IfElse chooses between two. When takes a function instead of a component, and calls it only when the condition holds, for a component that is costly to build, or that cannot be built otherwise, such as one that reads a pointer that may be nil."),
		Example("A timetable that warns of storms", controlFlowIf),

		Subheading("Each"),
		Paragraph("Each builds a component for each item of a slice. Its function gets the item in its own type, so a slice of stalls gives a stall, with no conversion. Empty is shown when the slice is empty."),
		Example("Stalls of the market", controlFlowEach),
		Example("A market with no stall", controlFlowEachEmpty),

		Subheading("Match"),
		Paragraph("Match is Go's switch where a component goes. Case pairs a value with a component; the compiler checks that each case's value has the type of Match's value, so a ferry's status cannot be matched against a word. Otherwise is shown when no case matches."),
		Example("A ferry's status", controlFlowMatch),

		Subheading("Repeat"),
		Paragraph("Repeat builds a number of components, for things counted rather than listed, such as placeholders while content loads, or stars for a rating."),
		Example("Placeholders and stars", controlFlowRepeat),

		Subheading("On the page, as values change"),
		Paragraph("These choose once, as the page is written. To choose again in the browser, as a value changes, the state addon keeps the same words as its reactions. ShowsWhen and RendersWhen are If: the first hides, keeping focus and typed text, and the second adds and removes. Lists with a list's Each is Each, KeyedBy pairs items as they move, and Empty works as here. Matches with a choice's Cases is Match, with StateCase typed to the choice's options."),
		CodeListing(controlFlowStateSnippet),
		Paragraph("The server writes each starting state, so the page reads before any script runs. Under them is the hyperscript addon, whose templates, HyperScriptTemplateIf and HyperScriptTemplateFor, and HyperScriptShow and HyperScriptHide with When, can be used directly."),

		Subheading("Content that comes later"),
		Paragraph("A part of a page that is slow to make can wait until after the page. The router addon's RouterDeferred loads it from a fragment, shows Pending's content until it arrives and Failed's if it cannot load, as a live region screen readers follow. It loads with the page, on sight or on the reader's intent."),
		ExternalLink("Read about parts that load later", "/addons/router#parts-that-load-later"),
		ExternalLink("Read about the hyperscript addon", "/addons/hyperscript"),
		ExternalLink("Read about the state addon", "/addons/state"),
	)
}
