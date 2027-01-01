package contacts

// contactsPage applies a post, if there was one, then shows the book as
// its address asks: the search and the page. The Toaster is the corner
// the toasts appear in; the server renders the change's toast inside it.
func contactsPage(page *Page) IsComponent {
	change := applyChange(page.Request())
	address, _ := ContactsRoute.Address(page)
	toaster := Toaster()
	if change.Toast != nil {
		toaster = Toaster(change.Toast)
	}
	return Stack(
		Stack(
			Heading(Text("Contacts")).Size2xl(),
			NewContactDialog(change.Draft),
		).DirectionRow().JustifyBetween().AlignCenter(),
		SearchForm(address.Query),
		Results(address, book.Search(address.Query)),
		toaster,
	).Gap(6)
}

// resultsFragment answers the search as it is typed, with the results
// for the address htmx sent: the field's value as q.
func resultsFragment(fragment *Fragment) IsComponent {
	address, _ := ResultsRoute.Address(fragment)
	return Results(address, book.Search(address.Query))
}
