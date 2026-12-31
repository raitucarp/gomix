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
			"StateFlag, for yes or no, such as whether a panel is open: Toggle, Set, Reset, Not, true while it is not set, and Chooses, which makes one change while the flag is set and another while it is not.",
			"StateText, for words, such as a name typed into a form: Set and Reset.",
			"StateChoice, for one of a set of options of a Go type, such as an order's status: Set, Reset, Is, true while an option is chosen, and IsOneOf, true while any of several is.",
			"StateList, for a list of items of a Go type, written for the page as JSON, empty or with starting items: Append, Remove, Toggle, Clear, Count, how many items it holds, and Includes, Lacks and IsEmpty, true while it holds an item or none.",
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
		Paragraph("The button tells assistive technology whether the panel is open, through aria-expanded, and ShowsWhen shows or hides the panel as the flag turns over. The flag starts false, so the server writes the panel hidden."),
		Example("A value bound to a field", stateBinding),

		Subheading("Lists and branches"),
		Paragraph("The control flow guide's If, Each and Match choose once, as the server writes the page. These reactions choose again in the browser, each time a value changes, and keep the words of the guide:"),
		Bullets(
			"ShowsWhen shows the component while a test is true and hides it with the hidden attribute while it is false. The element stays, so focus, scroll and typed text survive. It is the advised way to show and hide.",
			"RendersWhen puts the component's children on the page while a test is true and takes them off while it is false. Use it for heavy content, or content that must not run while away.",
			"Lists writes a list's items, built by the list's Each, and keeps them in step as the list changes. KeyedBy names a field that tells items apart, and Empty stands in for no items.",
			"Matches shows one component for each option of a choice, from the choice's Cases, each made with StateCase, and Otherwise while no case matches. StateCase takes an option of the choice's own type, so a case for another set of options does not compile.",
		),
		Paragraph("The server writes each part as it starts: a flag starting false writes its part hidden or left out, the starting items are written as items, and the starting option's branch is the one shown. The page reads well before any script runs."),
		Example("A basket", stateBasket),
		Paragraph("Each button says whether its item is in the basket, through aria-pressed, and Toggle adds or takes the item. Each gives an item's look once: the server writes the bread with it, and the page fills a template with it for each item it adds. Read an item's fields through the StateListed it is given, with Text and Value, and Remove takes it out of the list."),
		Example("A status board", stateFerryBoard),
		Paragraph("Every branch is on the page from the start, so switching is instant. The board is a polite live region, so screen readers read the status as it changes."),
		Example("A timetable on request", stateTimetable),
		Paragraph("The timetable is not on the page until it is asked for, and leaves when it is closed. The children wait in an inert template element; hyperscript starts any script among them as they come back."),

		Subheading("State machines"),
		Paragraph("Some components may only move between a few states, in a set order: a booking is chosen, then confirmed, then booked; a dialog is open or closed, never both. StateMachine keeps such a component's state as a value that changes only through the transitions its design allows, in the words of statecharts."),
		Bullets(
			"The states are a Go type, such as string constants, and StateMachine starts in one of them.",
			"From gives a state its transitions, each made with StateTransition from an event to the state it goes to. The target has the machine's own type, so a transition to a state of another machine does not compile.",
			"When takes a transition only while a test holds. Of a state's transitions for one event, the first whose When holds is taken, so a last one without When catches the rest. An event the current state has no transition for is ignored.",
			"Then runs commands as a transition is taken, Leaving as a state is left, and Entering as one is entered, in that order. Entering waits until the page shows the new state, so it can focus what the state shows. It does not run as the machine starts, so a page does not move focus as it loads.",
			"StateTransitionAfter goes to a state once the machine has been in a state for a time. Leaving the state stops the wait, and entering it again starts a new one.",
			"A transition's event is one of your own, which Send sends from inside the component the machine runs on, or one of the browser's, such as HyperScriptEventMouseEnter, heard on that component.",
		),
		CodeListing(stateMachineSnippet),
		Paragraph("Runs puts the machine on a component, which holds its state and keeps data-state equal to it, written by the server as it starts. Styles styles the component in a state, and StylesInside an element inside it. Read the state with Is, IsOneOf, Cases and Shows, as a choice is read."),
		Example("A booking", stateBooking),
		Paragraph("There are two seats. Book one, then another, and the count falls to none; book again and the same Confirm puts you on the waiting list, because the transition to booked is tried first and only holds while a seat is left. Start again runs its Then, which puts the seats back. Each state's Entering moves focus to the button of the step it shows, so a keyboard reader goes on from where the step appears, and the steps are a polite live region screen readers follow."),

		Example("A notice that leaves", stateSavedNotice),
		Paragraph("Save, and the notice leaves after five seconds; save again and the wait starts over, because entering the state again starts a new one. A message that leaves on its own can leave before someone has read it, so while the pointer or focus is on the notice it is held, a state without the timer, and leaving it starts the wait again. The machine says so in its own states, with the browser's mouseenter, mouseleave, focusin and focusout as events. Dismissing it from the keyboard sends focus back to the button that showed it."),

		Subheading("Nested and parallel states"),
		Paragraph("A state can hold a machine of its own. While runs machines only while this machine is in a state: a speed control that exists only while the radio plays, a form's steps inside its editing state. Each nested machine has its own Go type of states, so its states and its parent's cannot be mixed up."),
		Bullets(
			"Entering the state starts each nested machine in its first state. Leaving it leaves theirs first, innermost first, running their Leaving commands and stopping their timers. While the state is left, they are in none of their states, so their Is is false and their attribute is empty.",
			"An event goes first to the machines inside the current state. The parent takes it only if none of them did, so a nested machine can answer an event its parent would also answer.",
			"Machines given together run side by side, parallel states in the words of statecharts: While with several machines, or Runs with several at the top. Each is in one of its states at once, and each takes the events it has transitions for, in the order given.",
			"Resuming enters a state as it was left, a history state in the words of statecharts: its nested machines go back to the states they were in, rather than their first. Their own nested machines start afresh; ResumingAll resumes every depth. A machine never left starts in its first state.",
			"Each machine keeps its state in an attribute of its own on the component, so Styles styles each one apart. data-state holds the state when Runs is given one machine.",
		),
		CodeListing(stateMachineNestedSnippet),
		Example("A harbour radio", stateHarbourRadio),
		Paragraph("The playback and the sound run side by side: mute while stopped, playing or paused, and the playback does not change. The speed runs only while the radio plays, so Faster appears with Pause. Play after Pause is Resuming, so the speed comes back as it was; stop, and Play starts again at normal speed. The buttons say whether they are on through aria-pressed, and as Play and Pause trade places, Entering moves focus to the one shown."),

		Subheading("Final states and transitions without an event"),
		Paragraph("A nested machine can end. Final marks the states in which a machine is done, and entering one sends the machine's Finished, an event its parent can take a transition on, as a form moves on once its last step is done. IsFinished is true while the machine is in a final state, for a When that waits for machines side by side to finish together. A final state has no transitions of its own, and the server refuses to write one that does."),
		Paragraph("StateTransitionAlways is taken without an event, as soon as the machine is in its state and its When holds: as the state is entered, and whenever a value the test reads changes while in it. The page watches the test, so a value changed anywhere, by any reaction, moves the machine. Without When it is taken as soon as the state is entered, so the state only chooses where to go next. Entering commands then run only if the page did show their state."),
		Example("Checking in", stateCheckIn),
		Paragraph("Finish both steps and the steps machine enters done, its final state; its Finished moves the check-in to boarded, and focus goes to the message. Let the minutes run out while checking in instead, and the transition without an event closes the gate: no button sends an event to the machine, the counter changing is enough. Each step's Entering moves focus to its button."),

		Subheading("A store for the whole page"),
		Paragraph("AcrossPage puts a value in a store the whole page shares, rather than on the component that holds it. The router keeps the page as it swaps what changes, so the store keeps its values from page to page."),
		Paragraph("The corner shop is two pages with a cart. Add something on one page, go to the other, and the cart still holds it."),
		pageLinks(pageLink{"Visit the corner shop", stateShopRoute.Href(stateShopAddress{Item: shopItems[0].slug})}),

		Subheading("Values saved in the browser"),
		Paragraph("SavedInBrowser keeps a value in the browser's local storage under a key, so it outlives the visit and every tab of the site shares it. The key is a StateStorageKey, declared once as a constant; give it a new name when the kind of value saved under it changes."),
		Paragraph("The server writes the starting value, so the page reads before any script runs; as the page starts, it takes the saved value instead, when the browser keeps one. Every change is written back, an item added to a list included, and a change made in another tab arrives here too. A value both AcrossPage and saved reads the browser only while the store is empty."),
		Example("A note kept between visits", stateSavedNote),
		Paragraph("Type a note and reload the page: the note and the count come back. Open the page in a second tab and type there; this tab follows."),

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
