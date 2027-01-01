package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   24,
		Slug:    "contacts",
		Title:   "Build a contacts app",
		Summary: "An address book searched as you type with htmx, pages of plain links, a dialog that adds a contact, and toasts the server renders.",
		Icon:    func() IsComponent { return LuBookUser() },
		Content: contactsTutorial,
	})
}

func contactsTutorial() IsComponent {
	return Content(
		Headline("Build a contacts app"),
		Lead("An address book for the neighbours. Search it as you type, go through it a page at a time, add someone in a dialog, delete someone with a button, and a toast in the corner says what changed. Every part works as a plain page first; htmx makes the search live."),
		Paragraph("The finished code is the module examples/tutorials/contacts. Its doc.go includes the htmx addon and the Lucide icons."),
		CodeListing(SourceFile(ContactsSource, "doc.go")),

		Subheading("1. Contacts and the book"),
		Paragraph("A contact matches a search when its name, email address or telephone number holds it, whatever its case."),
		CodeListing(SourceFile(ContactsSource, "contact.go")),
		Paragraph("The book keeps the contacts behind a mutex. Search returns the matches sorted by name, and Remove gives back what it removed, so the page can name it."),
		CodeListing(SourceExcerpt(ContactsSource, "address_book.go", "AddressBook.Search")),
		CodeListing(SourceExcerpt(ContactsSource, "address_book.go", "AddressBook.Remove")),

		Subheading("2. One address for the page and the fragment"),
		Paragraph("What the list shows is an address: the search and the page, in the query string. The page and the fragment of results take the same address type, so the search means the same thing to both."),
		CodeListing(SourceFile(ContactsSource, "routes_typed.go")),

		Subheading("3. Search as you type"),
		Paragraph("Without script, the search is a form that gets the page with the search in its address. With htmx, the field asks the fragment itself. TriggerWith names the events: On(HtmxInput) with Changed and Delay sends the search once typing pauses and only if the value changed, and On(HtmxSearch) answers the field's clear button. The answer replaces the results."),
		CodeListing(SourceExcerpt(ContactsSource, "search_form.go", "SearchForm")),
		CodeListing(SourceExcerpt(ContactsSource, "contacts_page.go", "resultsFragment")),

		Subheading("4. A page at a time"),
		Paragraph("pageOf cuts the matches into pages, keeping the page asked for within the pages there are."),
		CodeListing(SourceFile(ContactsSource, "page_of.go")),
		Paragraph("Pagination works out on the server which page numbers to show, with ellipses between. LinkTo makes each number a plain link, which the route writes with the search kept in it, so paging needs no script."),
		CodeListing(SourceExcerpt(ContactsSource, "results.go", "Results")),
		preview(ContactsSampleResults()),

		Subheading("5. A card for each contact"),
		Paragraph("Each card links to write to the contact or call them. The delete button is a form of its own: a button can carry a name and a value, so it posts the contact's number without a hidden field."),
		CodeListing(SourceExcerpt(ContactsSource, "contact_card.go", "ContactCard")),
		preview(ContactsSampleCard()),

		Subheading("6. Add a contact in a dialog"),
		Paragraph("The dialog holds an ordinary form that posts to the page. The server checks the fields: a name, an email address that net/mail parses, and a telephone number of digits and spaces, if there is one."),
		CodeListing(SourceExcerpt(ContactsSource, "draft.go", "readDraft")),
		Paragraph("When the server refuses the form, the page comes back with the dialog already open, DefaultOpen, the fields as they were typed and a problem beside each bad one."),
		CodeListing(SourceExcerpt(ContactsSource, "new_contact_dialog.go", "NewContactDialog")),

		Subheading("7. Say what changed with a toast"),
		Paragraph("applyChange does what a post asks: a delete button names a contact to remove, and anything else is the dialog's form. Each change comes with a toast; a refused form comes back as a draft instead."),
		CodeListing(SourceExcerpt(ContactsSource, "change.go", "applyChange")),
		Paragraph("The page applies the change first, then shows the book. The Toaster is the corner toasts appear in, a region that screen readers watch; the server renders the change's toast inside it, and it leaves on its own."),
		CodeListing(SourceExcerpt(ContactsSource, "contacts_page.go", "contactsPage")),

		Subheading("8. Run it"),
		CodeListing(SourceExcerpt(ContactsSource, "routes.go", "Routes")),
		CodeListing(SourceFile(ContactsSource, "cmd/contacts/main.go")),
		CodeListing(contactsRunCommands),
		Paragraph("Type part of a surname and watch the results follow; clear the field with its button. Add someone with a bad telephone number to see the dialog come back open, then delete them and read the toast."),
	)
}
