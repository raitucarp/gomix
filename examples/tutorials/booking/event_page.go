package booking

import (
	"errors"
	"net/http"
)

// eventPage shows an event and its booking form. A post books: when the
// draft is good and the seats are there, the browser is sent to the new
// booking's page; otherwise the form comes back with what went wrong.
func eventPage(page *Page) IsComponent {
	address, _ := EventRoute.Address(page)
	event, found := office.Event(address.Slug)
	if !found {
		page.Response().WriteHeader(http.StatusNotFound)
		return notFound("That event is not on.")
	}
	draft, refusal := blankDraft(), ""
	if page.Request().Method == http.MethodPost {
		draft = readDraft(page.Request())
		if draft.Valid() {
			booking, err := office.Book(event.Slug, draft)
			if err == nil {
				return seeOther(page, BookingRoute.Href(BookingAddress{Reference: booking.Reference}))
			}
			refusal = refusalOf(err)
		}
		page.Response().WriteHeader(http.StatusUnprocessableEntity)
	}
	return Stack(
		Stack(
			StyledText(FormatDate(event.Starts).DateStyleFull().TimeStyleShort()).ToneMuted(),
			Heading(Text(event.Title)).Size2xl(),
			StyledText(Text(event.Summary)).SizeLarge(),
			SeatsLeft(event, office.SeatsLeft(event.Slug)),
		).Gap(3),
		If(refusal != "", Alert(AlertTitle(Text(refusal))).StatusWarning()),
		BookingForm(event, draft),
	).Gap(6)
}

// refusalOf says why the box office refused a booking.
func refusalOf(err error) string {
	if errors.Is(err, errNotEnough) {
		return "Not enough seats are left for that: try fewer."
	}
	return "That event is not on."
}

// notFound says what was not found, with a way back.
func notFound(what string) IsComponent {
	return Stack(
		Heading(Text(what)).Size2xl(),
		Link(Text("See what's on")).Href(homePath),
	).Gap(4)
}
