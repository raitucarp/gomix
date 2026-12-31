// Package hyperscript writes hyperscript in Go: every feature, command and
// expression of hyperscript's reference, as typed values, so the compiler
// checks a script and no name is typed as text in two places.
//
// # Scripts
//
// HyperScript takes a component and returns its Script, in the way of
// Motion and Router. Features go on it, and each runs commands:
//
//	open := NewClass()
//	HyperScript(Button(Text("Menu"))).
//		On(EventClick, Toggle(open).On(Element(menu))).
//		On(Listen(EventClick).Elsewhere(), Remove(open).From(Element(menu)))
//
// On waits for an event, with Listen's options: Every, Once, Filter,
// Taking, Count, From, Elsewhere, Within, Debounced, Throttled, Or and
// Queue. Init runs once, Live runs again whenever a value it reads
// changes, When runs as one value changes, and Bind keeps two places
// equal. Mutation, Intersection and EventResize watch an element.
//
// # Commands
//
// Each of hyperscript's commands is a function: Add, Remove, Toggle, Take,
// Put, Set, Increment, If, ForEach and the repeats, Wait, Send, Fetch,
// Transition, Show, Hide, Measure, Morph, Render, Pick and the rest. Their
// options are methods, so Fetch(url).As(FetchJson).DoNotThrow() reads as
// the hyperscript it writes.
//
// # Expressions
//
// Literals (Words, Number, Array, Object, Json, Duration, Length, Lambda),
// magic values (Me, It, CurrentEvent, Body), variables (LocalVariable,
// ElementVariable, DomVariable, GlobalVariable) and references (Element,
// Query with a typed Selector, Attribute, Style, Closest, Next) are
// values. Their methods are hyperscript's operators: Property, Method,
// Plus, Equals, Contains, Matches, As, Where, SortedBy, MappedTo and more.
//
// Names of the browser are constants: HtmlEvent, PropertyName, MethodName,
// AttributeName, StyleProperty, Tag and Pseudo. Names of your own are made
// for you: NewEvent, NewClass, NewFunction, NewBehavior, NewTemplate and
// NewComponent each give a name nothing else has.
//
// # Definitions
//
// Functions, behaviors, workers, sockets and event sources belong to no
// element: Definitions puts them in a script of their own on the page.
// Templates are written with NewTemplate and its parts, Markup, Around,
// TemplateFor and TemplateIf, and filled with Render; NewComponent makes
// elements of your own from a template.
//
// Addon loads hyperscript, and the extensions a page names: components,
// event sources, sockets, workers, Tailwind's strategies and the debugger.
//
//gomix:alias HyperScript
package hyperscript
