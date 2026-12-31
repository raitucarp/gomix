package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   3,
		Slug:    "hyperscript",
		Title:   "hyperscript",
		Summary: "All of hyperscript, written in Go: handlers, commands, expressions, templates and components.",
		Icon:    AddonIcon("hyperscript"),
		Content: hyperscriptPage,
	})
}

func hyperscriptPage() IsComponent {
	return Content(
		Headline("hyperscript"),
		Lead("hyperscript is a small language for the browser that reads like English: on click toggle .open on the menu. The addon writes the whole of it in Go, so the compiler checks every script, and no name of an event, a class, an element or a function is ever typed as text."),

		Subheading("Install"),
		Paragraph("HyperScriptAddon loads hyperscript on every page, with the extensions you name: HyperScriptExtensionComponent for elements of your own, HyperScriptExtensionWorker, HyperScriptExtensionSocket and HyperScriptExtensionEventSource for work away from the page, HyperScriptExtensionTailwind for Tailwind's ways of hiding, and HyperScriptExtensionDebugger for Breakpoint. Applying it again only adds extensions not loaded yet, so the state addon and a page can both ask for it."),
		CodeListing(hyperscriptInstallSnippet),

		Subheading("Scripts and handlers"),
		Paragraph("HyperScript takes a component and returns its script, in the way of Motion and Router. Features go on it, and each runs commands. On runs them as an event happens; HyperScriptListen gives the event options:"),
		Bullets(
			"Every and Once: answer each event at once, or only the first.",
			"Filter and Taking: answer only events for which a condition holds, reading the event's properties.",
			"Count, CountBetween and CountFrom: answer only the third click, the second to the fourth, or the second and every one after.",
			"From and Elsewhere: listen on another element, or anywhere but this one.",
			"Within: answer only events on elements inside this one that a selector picks.",
			"Debounced and Throttled: wait for events to pause, or answer at most once in an interval.",
			"Or and Queue: answer another event with the same commands, and say what to do with events that come while busy.",
		),
		Example("A menu that closes when you click elsewhere", hyperscriptMenu),
		Paragraph("The menu's toggle keeps aria-expanded in step, and the wrapper listens for clicks anywhere else on the page."),
		Example("Search that waits for a pause", hyperscriptSearch),
		Paragraph("Each keystroke is an input event, but the handler runs once typing pauses for 400 milliseconds, so the count of searches sent grows slowly."),
		Paragraph("Besides On, a script has Init, which runs once as the element starts; Live, which runs again whenever a value it reads changes; When, which runs as one value changes; and Bind, which keeps a variable and a form control equal. HyperScriptMutation, HyperScriptIntersection and HyperScriptEventResize watch the element itself: its attributes and children, whether it is in view, and its size."),

		Subheading("Commands"),
		Paragraph("Each of hyperscript's commands is a function, and its options are methods, so a command reads like the hyperscript it writes: HyperScriptToggle(open).On(menu).For(time.Second) writes toggle .open on the menu for 1s. Commands run one after another, and a command that waits, such as Wait or Fetch, holds the next until it is done."),
		Example("Tabs that take the selection from each other", hyperscriptTabs),
		Paragraph("HyperScriptTakeAttribute moves aria-selected to the clicked tab and leaves false on the others, and the panels show and hide through their hidden attribute."),
		Example("A countdown", hyperscriptCountdown),
		Paragraph("HyperScriptForEach goes through the numbers, and HyperScriptWait holds each for a second. The button is disabled until the countdown ends."),
		Example("Measure, transition and pick", hyperscriptMeasure),
		Example("Fetch the site's icon", hyperscriptFetch),
		Paragraph("Fetch waits for the answer and keeps it as HyperScriptIt, as text unless As asks for JSON, HTML or the response itself."),

		Subheading("Expressions"),
		Paragraph("Anything a command reads is an expression, and every expression is a Go value with hyperscript's operators as methods:"),
		Bullets(
			"Literals: HyperScriptWords for text, HyperScriptNumber, HyperScriptArray, HyperScriptObject, HyperScriptJson for any Go value, HyperScriptDuration from a time.Duration, HyperScriptLength from a CSS length, HyperScriptTemplate for text joined from parts, and HyperScriptLambda for a function.",
			"The element and the event: HyperScriptMe, HyperScriptIt, HyperScriptCurrentEvent, HyperScriptEventDetail, HyperScriptBody and the rest of hyperscript's magic values.",
			"Variables, each with a name made for it: HyperScriptLocalVariable for one handler, HyperScriptElementVariable for one element, HyperScriptDomVariable for an element and everything inside it, and HyperScriptGlobalVariable for the page.",
			"References: HyperScriptElement for a component, HyperScriptQuery with a typed selector, HyperScriptAttribute, HyperScriptStyle, HyperScriptClosest, HyperScriptNext and HyperScriptPrevious, and HyperScriptFirst, HyperScriptLast and HyperScriptRandom.",
			"Operators: Property, At and Method; Plus, Minus, Times and Modulo; Equals, IsGreaterThan, Contains, Matches, StartsWith, IsBetween and IsEmpty; And, Or, HyperScriptNot, HyperScriptNo and HyperScriptSome; As, with conversions such as HyperScriptConversionInt; Where, SortedBy, MappedTo, SplitBy and JoinedBy.",
		),
		Paragraph("Names of the browser are constants: HyperScriptEventClick, HyperScriptPropertyValue, HyperScriptMethodFocus, HyperScriptAttributeAriaExpanded, HyperScriptStyleOpacity, HyperScriptTagButton and HyperScriptPseudoFocus. Names of your own are made for you: HyperScriptNewEvent, HyperScriptNewClass, HyperScriptNewFunction, HyperScriptNewBehavior, HyperScriptNewTemplate and HyperScriptNewComponent each give one nothing else has. A class made with HyperScriptNewClass has a Name for the stylesheet that styles it."),

		Subheading("Templates"),
		Paragraph("HyperScriptNewTemplate declares a template, and HyperScriptRender fills it. Its parts are components: HyperScriptMarkup writes one, HyperScriptAround puts parts inside one, HyperScriptTemplateFor repeats parts for each item, with Where to filter and Else for an empty list, and HyperScriptTemplateIf writes parts only when a condition holds. HyperScriptInterpolate puts a value into a component's text or attributes, escaped as HTML."),
		Example("A market list rendered from a template", hyperscriptTemplate),
		Paragraph("A Live feature renders the template again whenever the filter changes. Render's result is HTML, put into the list."),

		Subheading("Components"),
		Paragraph("HyperScriptNewComponent makes an element of your own from a template, with the component extension. Input declares a value each copy is given, Use makes a copy, and HyperScriptSlot and HyperScriptNewSlot place the children a copy is given. Each copy keeps its own DOM variables, so copies count apart."),
		Example("A stepper used twice", hyperscriptComponent),

		Subheading("Definitions"),
		Paragraph("Functions, behaviors, workers, sockets and event sources belong to no element. HyperScriptDefinitions puts them in a script of their own on the page. A function made with HyperScriptNewFunction is defined with Def, with Catch and Finally for what fails, and called with Call. A behavior made with HyperScriptNewBehavior is a set of features many elements install."),
		Example("Chips that remove themselves, from one behavior", hyperscriptBehavior),
		Example("Work in a worker", hyperscriptWorker),
		Paragraph("The worker runs its functions away from the page, so the page stays responsive while it counts. Sockets and event sources are declared the same way, from a parsed URL; an event a server sends is a HyperScriptServerEvent constant, declared once for the server that sends it and the page that listens:"),
		CodeListing(hyperscriptDefinitionsSnippet),

		Subheading("Every function"),
		hyperscriptReference(),

		Subheading("What it compiles to"),
		Paragraph("Each feature goes in the component's _ attribute, which hyperscript reads. Names of your own are numbered, after what they name. The menu above is written as:"),
		CodeListing(hyperscriptCompiledSnippet),
		Paragraph("Every form the addon writes is checked against hyperscript 0.9.94: that it parses, and that it does what its Go name says."),
		Note("hyperscript's reference also lists an intercept feature, for service workers, but no release ships it yet, so the addon does not write it. The worker extension of 0.9.94 cannot find hyperscript's address once the page has loaded; the addon gives it the address, so workers start."),
		ExternalLink("Read hyperscript's reference", "https://hyperscript.org/reference/"),
	)
}
