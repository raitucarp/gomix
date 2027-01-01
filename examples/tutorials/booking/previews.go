package booking

import "time"

// sampleEvent is an evening for the documentation's previews.
var sampleEvent = Event{
	Slug: "night-sky", Title: "The night sky in winter",
	Summary: "An astronomer shows what to look for on a clear night, with a telescope on the terrace afterwards.",
	Starts:  time.Date(2027, time.January, 14, 19, 30, 0, 0, time.UTC), Seats: 60,
}

// SampleEventCard is the event in the list, with 14 seats left.
func SampleEventCard() IsComponent {
	return EventCard(sampleEvent, 14)
}

// SampleForm is the booking form after a post with problems.
func SampleForm() IsComponent {
	draft := Draft{TierCode: concessionTier.Code, SeatsText: "9", Name: "Ada Byron", Email: "ada",
		SeatsProblem: "Book from 1 to 6 seats.", EmailProblem: "Write an email address, such as ada@example.com."}
	return BookingForm(sampleEvent, draft)
}

// SampleTicket is a booking's ticket.
func SampleTicket() IsComponent {
	return Ticket(Booking{Reference: "K7QM2XWA", Event: sampleEvent, Tier: concessionTier, Seats: 2, Name: "Ada Byron", Email: "ada@example.com"})
}
