package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   14,
		Slug:    "state",
		Title:   "State",
		Summary: "Keep values on the page, written in Go, and change the page as they change.",
		Icon:    AddonIcon("state"),
		Content: statePage,
	})
}

func statePage() IsComponent {
	return Content(
		Headline("State"),
		Lead("Some of a page changes without asking the server: a counter, a panel that opens, a name typed into a badge. State keeps the values those parts read, declared in Go, and says how the page changes as they change. It compiles to hyperscript's reactivity, so no script of your own runs in the browser."),

		Subheading("Install"),
		Paragraph("StateAddon loads hyperscript, which runs the reactions, and starts them again on content the router swaps in."),
		CodeListing(stateInstallSnippet),

		Subheading("Values"),
		Paragraph("A value has a kind and a starting value. Each kind allows only the changes that make sense for it, so the compiler stops a number from being toggled:"),
		Bullets(
			"StateNumber, for counts and amounts: Add, Subtract, Set and Reset.",
			"StateFlag, for yes or no, such as whether a panel is open: Toggle, Set, Reset, and Chooses, which makes one change while the flag is set and another while it is not.",
			"StateText, for words, such as a name typed into a form: Set and Reset.",
			"StateList, for a list of items of a Go type, written for the page as JSON: Append, Remove, Clear, and Count, how many items it holds.",
		),
		CodeListing(stateValuesSnippet),
		Paragraph("A value is a Go variable, and every part of the page that reads or changes it is given that variable. The page refers to it by a name made for it, so no name is typed twice and none can be misspelled."),

		Subheading("Reactions"),
		Paragraph("State takes a component and returns its reactions, in the way of Motion and Router. Each reaction says when the component changes:"),
		Bullets(
			"Holds gives the component values. Everything inside it shares them.",
			"On makes changes as an event happens; OnClick, OnInput and OnSubmit are its shortcuts.",
			"Shows keeps the component's text equal to a value. The page is written with the starting value, so it shows before any script runs.",
			"Follows makes changes as the component starts, and again whenever a value they read changes.",
			"OnChange makes changes each time one value changes.",
			"Binds keeps a form control and a value in step both ways.",
			"OnStart makes changes once, as the component starts.",
		),
		Example("A counter", stateCounter),
		Paragraph("The counter holds its count, so two counters on a page count apart. The badge shows the count, and each button changes it."),
		Example("A panel that opens", stateDisclosure),
		Paragraph("The button tells assistive technology whether the panel is open, through aria-expanded, and the panel shows or hides as the flag turns over."),
		Example("A value bound to a field", stateBinding),

		Subheading("A store for the whole page"),
		Paragraph("AcrossPage puts a value in a store the whole page shares, rather than on the component that holds it. The router keeps the page as it swaps what changes, so the store keeps its values from page to page."),
		Paragraph("The corner shop is two pages with a cart. Add something on one page, go to the other, and the cart still holds it."),
		pageLinks(pageLink{"Visit the corner shop", stateShopRoute.Href(stateShopAddress{Item: shopItems[0].slug})}),

		Subheading("Commands"),
		Paragraph("A reaction's changes are hyperscript commands, so anything the hyperscript addon writes goes in a reaction beside a value's own changes, and a value goes wherever hyperscript reads one:"),
		Bullets(
			"HyperScriptShow and HyperScriptHide show and hide an element, through its hidden attribute with HyperScriptVisibilityHidden.",
			"HyperScriptFocus moves the keyboard's focus to it.",
			"HyperScriptSet keeps an attribute equal to a value, named by a constant such as HyperScriptAttributeAriaExpanded or HyperScriptAttributeAriaPressed.",
			"HyperScriptSend fires an event, made with HyperScriptNewEvent, for reactions and scripts that wait for it.",
			"HyperScriptHaltEventDefault keeps the browser from doing what an event would do, such as sending a form.",
		),
		Paragraph("HyperScriptMe is the component itself and HyperScriptElement is another, given the component rather than its id; a component with no id is given one. On waits for any event the hyperscript addon names, such as HyperScriptEventKeyDown, or for one of the page's own. HyperScriptNewEvent declares one, and HyperScriptSend and On are both given it, so the event cannot be sent under one name and awaited under another:"),
		CodeListing(stateEventsSnippet),
		ExternalLink("Read about the hyperscript addon", "/addons/hyperscript"),

		Subheading("What it compiles to"),
		Paragraph("Each reaction is a hyperscript feature, in the component's _ attribute. A value a component holds is a hyperscript variable on that element, read by everything inside it; a value in the store is a global one. Each is named for it and numbered. The counter above is written as:"),
		CodeListing(stateCompiledSnippet),
		ExternalLink("Read about hyperscript's reactivity", "https://hyperscript.org/docs/reactivity/"),
	)
}
