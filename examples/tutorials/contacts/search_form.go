package contacts

import "time"

// searchDelay is how long typing must pause before the search is sent.
const searchDelay = 300 * time.Millisecond

// SearchForm searches the book. Without script it is a form that gets the
// page with the search in its address. With htmx the field itself asks the
// results fragment as it changes: TriggerWith names the events, a change
// of value (Changed) once typing pauses (Delay), and the search field's
// own search, as its clear button sends; the answer replaces the results.
func SearchForm(query string) IsComponent {
	field := Input().TypeSearch().Name(queryField).Value(query).Placeholder("Search by name, email or phone").AutoComplete("off")
	return Form(
		Field(
			FieldLabel(Text("Search")),
			Htmx(field).Get(string(ResultsRoute.Path())).
				TriggerWith(HtmxOn(HtmxInput).Changed().Delay(searchDelay), HtmxOn(HtmxSearch)).
				Target(HtmxSelector("#"+resultsAnchor)).Swap(HtmxSwapOuterHTML),
		),
	).Action(string(ContactsRoute.Path())).MethodGet()
}
