package guestbook

import "time"

// signFragment answers the form when htmx sends it. The form swaps itself
// for the first part of the answer: the form again, empty after signing or
// with the problems. The entry list is marked SwapOutOfBand, so htmx puts
// it in place of the element with the same identifier, the list on the
// page, wherever it is. HtmlFragment groups the two parts without an
// element around them.
func signFragment(fragment *Fragment) IsComponent {
	draft := sign(fragment.Request(), time.Now())
	if !draft.Valid() {
		return signForm(draft)
	}
	return HtmlFragment(
		signForm(draft),
		Htmx(entryList(book.Entries())).SwapOutOfBand(),
	)
}
