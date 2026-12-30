package addon

import "time"

// Examples of the htmx page that need a server to answer them. They
// compile with the site, so the code the page quotes is code that builds,
// but no page renders them.

// subscribeForm posts its field and replaces itself with the answer,
// disabling its button and showing #saving while the request runs.
func subscribeForm() IsComponent {
	form := HtmlForm().Element().Children(
		HtmlInput().Name("email").Placeholder("you@example.com"),
		HtmlButton(Text("Subscribe")),
		Span(Text("Saving…")).Element().Id("saving").Class("htmx-indicator"),
	)
	return Htmx(form).
		Post("/subscribe").
		SwapOuterHTML().
		Indicator("#saving").
		DisabledElement(HtmxFind("button"))
}

// contactRow deletes its contact after asking, and removes itself.
func contactRow() IsComponent {
	remove := Htmx(HtmlButton(Text("Delete"))).
		Delete("/contacts/42").
		Confirm("Delete this contact?").
		Target(HtmxClosest("tr")).
		SwapOuterHTML().
		SwapDelay(300 * time.Millisecond)
	return Tr(Td(Text("Ada Lovelace")), Td(remove))
}

// activeSearch searches as the user types, sending the last search only
// and aborting one still in flight.
func activeSearch() IsComponent {
	search := HtmlInput().Name("query").Placeholder("Search contacts")
	return Htmx(search).
		Post("/search").
		TriggerWith(
			HtmxOn(HtmxInput).Changed().Delay(500*time.Millisecond),
			HtmxOn(HtmxSearch),
		).
		Target("#results").
		SyncReplace()
}

// newsTicker asks for fresh news every thirty seconds, and when another
// part of the page sends a "news-changed" event to the body.
func newsTicker() IsComponent {
	return Htmx(Div(Text("Loading the news…"))).
		Get("/news").
		TriggerWith(
			HtmxEvery(30*time.Second),
			HtmxOn(HtmxEventOf("news-changed")).From("body"),
		)
}

// nextPage loads the next page of results when it scrolls into view, and
// adds them after itself.
func nextPage() IsComponent {
	return Htmx(Div(Text("Loading more…"))).
		Get("/contacts?page=2").
		TriggerRevealed().
		SwapAfterEnd()
}

// voteButton sends a fixed value and a header with its request, and only
// the choice parameter.
func voteButton() IsComponent {
	return Htmx(HtmlButton(Text("Yes"))).
		Post("/vote").
		Vals(map[string]any{"choice": "yes", "ballot": 7}).
		Headers(map[string]string{"X-Source": "documentation"}).
		ParamsOnly("choice").
		RequestTimeout(5 * time.Second)
}

// uploadForm uploads a file, which needs multipart encoding, and includes
// the title field from outside the form.
func uploadForm() IsComponent {
	form := HtmlForm().Element().Children(
		HtmlInput().Name("file"),
		HtmlButton(Text("Upload")),
	)
	return Htmx(form).
		Post("/upload").
		MultipartEncoding().
		Include("#title").
		Validate()
}

// boostedNavigation turns its links into htmx requests that swap the
// body and push the address into the history.
func boostedNavigation() IsComponent {
	return Htmx(Nav(
		A(Text("Home")).Href("/"),
		A(Text("Contacts")).Href("/contacts"),
	)).Boost()
}

// tabLink swaps the tab's panel in and pushes its address, so the back
// button returns to the previous tab.
func tabLink() IsComponent {
	return Htmx(A(Text("Settings")).Href("/settings")).
		Get("/settings/panel").
		Target("#tab-panel").
		PushURLTo("/settings").
		Transition().
		ScrollTop()
}

// countBadge is part of a fragment: it replaces the element with the same
// id, wherever that is on the page, beside the fragment's main content.
func countBadge() IsComponent {
	badge := Span(Text("3")).Element().Id("cart-count")
	return Htmx(badge).SwapOutOfBand()
}
