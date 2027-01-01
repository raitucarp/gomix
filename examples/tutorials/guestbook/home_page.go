package guestbook

import "time"

// homePage is the form and the entries. A POST from a browser without
// script lands here: the page signs the guestbook and is drawn again,
// with the new entry or with the form's problems.
func homePage(page *Page) IsComponent {
	draft := sign(page.Request(), time.Now())
	return Stack(
		Heading(Text("Sign our guestbook")).Size2xl(),
		StyledText(Text("Tell us about your visit. Your words appear below for every visitor to read.")).ToneMuted(),
		signForm(draft),
		Heading(Text("What visitors wrote")).SizeLarge(),
		entryList(book.Entries()),
	).Gap(6)
}
