// Package state keeps values on the page and changes the page as they
// change, written in Go and compiled to hyperscript's reactivity.
//
// # Values
//
// A value has a kind and a starting value. Each kind allows only the
// changes that make sense for it, so the compiler stops a number from
// being toggled:
//
//	count := Number(0)
//	open := Flag(false)
//	name := Text("Ada Lovelace")
//	status := Choice(Boarding)
//	cart := List[Item]()
//
// A value is a Go variable, and the page refers to it by a name made for
// it, so no name is typed in two places. It belongs to the component that
// holds it, and everything inside that component shares it. AcrossPage
// puts it in the page-wide store instead, shared by the whole page and
// kept as the router swaps pages:
//
//	theme := Text("light").AcrossPage()
//
// SavedInBrowser keeps a value in the browser's local storage under a
// key, so it outlives the visit and the site's tabs share it. The server
// writes the starting value, the page reads the saved one as it starts,
// and every change is written back:
//
//	const cartKey StorageKey = "cart"
//	cart := List[Item]().SavedInBrowser(cartKey)
//
// # Reactions
//
// State takes a component and returns its Reactions, in the way of Motion
// and Router. Each reaction says when the page changes:
//
//	State(Card(
//		State(Button(Text("−"))).OnClick(count.Subtract(1)),
//		State(Output()).Shows(count),
//		State(Button(Text("+"))).OnClick(count.Add(1)),
//	)).Holds(count)
//
// Holds gives a component its values. On and its shortcuts change values
// as events happen, Shows keeps an element's text equal to a value,
// Follows runs changes again whenever what they read changes, OnChange
// runs them when one value changes, Binds keeps a form control and a value
// in step both ways, and OnStart runs changes once, as the element starts.
//
// # Lists and branches
//
// Four reactions choose again in the browser as values change, with the
// words of the core control flow components:
//
//	State(Card(...)).ShowsWhen(open)       // hides, keeping focus
//	State(Box(...)).RendersWhen(open)      // adds and removes the children
//	State(Ul()).Lists(cart.Each(func(item Listed[Item]) components.IsComponent {
//		return Li(Text(item.Text(func(item *Item) any { return &item.Name })))
//	}).KeyedBy(func(item *Item) any { return &item.Id }).Empty(Li(Text("Empty"))))
//	State(Box()).Matches(status.Cases(
//		Case(Boarding, Alert(...)),
//	).Otherwise(Alert(...)))
//
// The server writes each part as it starts, so the page reads before any
// script runs.
//
// A Machine is a value that changes only through the transitions its
// design allows, each taken on an event, in the words of statecharts:
//
//	door := Machine(Closed).
//		From(Closed, Transition(opened, Open), Transition(locked, Locked).When(hasKey)).
//		From(Open, Transition(closed, Closed)).
//		Entering(Open, hyperscript.Focus(panel))
//	State(Box(...)).Runs(door).Matches(door.Cases(...))
//
// An event the current state has no transition for is ignored, and of
// several for it, the first whose When holds is taken. TransitionAfter
// leaves a state after a time. Runs keeps an attribute equal to the
// state, which Styles and StylesInside style, and data-state too.
//
// While nests machines in a state, running only while the machine is in
// it, and machines given together run side by side:
//
//	player := Machine(Stopped).
//		From(Stopped, Transition(played, Playing)).
//		While(Playing, speed)
//	State(Box(...)).Runs(player, sound)
//
// A transition marked Resuming enters its target as it was left, its
// nested machines back in the states they were in, and ResumingAll does
// so at every depth: history states, in the words of statecharts.
//
// Final marks the states in which a machine is done; entering one sends
// its Finished, for the machine around it. TransitionAlways is taken with
// no event, as soon as its state and its When hold.
//
// Values are hyperscript expressions and places, so every command and
// operator of the hyperscript addon works with them: Send an event made
// with hyperscript.NewEvent, Set an attribute named by a constant such as
// hyperscript.AttributeAriaExpanded, or compare a value with Equals. No
// name of an event, element or attribute is typed as text.
//
// Addon loads hyperscript and starts the reactions of content the router
// swaps in.
//
//gomix:alias State
package state
