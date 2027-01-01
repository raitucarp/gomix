package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   17,
		Slug:    "guestbook",
		Title:   "Build a guestbook",
		Summary: "A form that htmx sends to the server, errors next to each field, an out-of-band swap, and a page that works without script.",
		Icon:    func() IsComponent { return LuNotebookPen() },
		Content: guestbookTutorial,
	})
}

func guestbookTutorial() IsComponent {
	return Content(
		Headline("Build a guestbook"),
		Lead("The Lantern Museum asks its visitors to sign a guestbook. Visitors write their name and a message; the server checks both, and either shows what is wrong next to each field or adds the entry to the top of the list. With htmx the page never reloads; without script, the same form still works."),
		Paragraph("The finished code is the module examples/tutorials/guestbook. Its doc.go includes the htmx addon, so Htmx, HtmxAddon and htmx's names, prefixed Htmx, are among the aliases."),
		CodeListing(SourceFile(GuestbookSource, "doc.go")),

		Subheading("1. Entries and the book"),
		Paragraph("An entry is a name, a message and when it was signed. The book keeps them newest first, behind a mutex, and hands out copies so a page can read them while someone else signs."),
		CodeListing(SourceFile(GuestbookSource, "entry.go")),
		CodeListing(SourceExcerpt(GuestbookSource, "guest_book.go", "GuestBook")),
		CodeListing(SourceExcerpt(GuestbookSource, "guest_book.go", "GuestBook.Sign")),

		Subheading("2. Check a draft"),
		Paragraph("A draft is what the form sent, with a problem for each field that has one. The browser checks the fields too, with Required and MaxLength, but anyone can send a form without a browser, so the server trims the fields and checks them again. Lengths are counted in characters, not bytes, so a name in Japanese is not cut short."),
		CodeListing(SourceExcerpt(GuestbookSource, "draft.go", "Draft")),
		CodeListing(SourceExcerpt(GuestbookSource, "draft.go", "checkDraft")),

		Subheading("3. Names, written once"),
		Paragraph("The page's address, the fragment's address, the fields' names and the identifier of the entry list are constants. The form, the server and htmx all refer to them, so they cannot drift apart."),
		CodeListing(SourceFile(GuestbookSource, "names.go")),

		Subheading("4. A form that works twice"),
		Paragraph("Each field is a Field with a label and its control. When the draft has a problem, If adds the error text and Invalid marks the field, which tells screen readers too."),
		CodeListing(SourceExcerpt(GuestbookSource, "sign_form.go", "textField")),
		Paragraph("The form itself is an ordinary form: Action and MethodPost send it to the page. Htmx adds hx-post, so once htmx has loaded it sends the form to the fragment instead; the target This and SwapOuterHTML put the answer in place of the form itself."),
		CodeListing(SourceExcerpt(GuestbookSource, "sign_form.go", "signForm")),
		preview(GuestbookSignForm(GuestbookCheckDraft("Grace", ""))),

		Subheading("5. Sign, with script or without"),
		Paragraph("sign reads the form from any POST request. A valid draft becomes an entry, and an empty draft comes back for the next visitor; a draft with problems comes back as it was, so the visitor can correct it."),
		CodeListing(SourceExcerpt(GuestbookSource, "signing.go", "sign")),
		Paragraph("The page calls it first. A browser without script posts the form here, and the page is drawn again with the new entry, or with the form's problems."),
		CodeListing(SourceExcerpt(GuestbookSource, "home_page.go", "homePage")),

		Subheading("6. Answer htmx with a fragment"),
		Paragraph("The fragment calls the same function. With a problem, it answers with the form alone, and the form swaps itself for the form with its errors."),
		Paragraph("After signing, two parts of the page change: the form empties and the list gains an entry. The answer holds both. The form comes first and goes where the form was; the list is marked SwapOutOfBand, so htmx puts it in place of the element with the same identifier, the list already on the page, wherever it is. HtmlFragment holds the two parts together without adding an element around them."),
		CodeListing(SourceExcerpt(GuestbookSource, "sign_fragment.go", "signFragment")),
		CodeListing(SourceExcerpt(GuestbookSource, "entry_list.go", "entryList")),

		Subheading("7. Show the entries"),
		Paragraph("Each entry is a Card with an Avatar of the signer's initials, their name and the date. Text escapes what it writes: a message with HTML in it shows the HTML as text, and no visitor can run a script on another's screen."),
		CodeListing(SourceExcerpt(GuestbookSource, "entry_list.go", "EntryCard")),
		preview(GuestbookEntryCard(GuestbookEntry{Name: "Grace", Message: "The room of ship lanterns is wonderful."})),

		Subheading("8. Run it"),
		Paragraph("Routes adds htmx to the page and the fragment beside it."),
		CodeListing(SourceExcerpt(GuestbookSource, "routes.go", "Routes")),
		CodeListing(SourceFile(GuestbookSource, "cmd/guestbook/main.go")),
		CodeListing(guestbookRunCommands),
		Paragraph("Sign with an empty message to see the errors, then sign properly: the form empties and your entry appears at the top. Then turn JavaScript off in the browser and sign again; the page reloads, and the guestbook works just the same."),
	)
}
