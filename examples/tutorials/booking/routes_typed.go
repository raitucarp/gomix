package booking

import "time"

// EventAddress names an event by its slug, as in /events/night-sky/.
type EventAddress struct {
	Slug string `route:"slug"`
}

// BookingAddress names a booking by its reference, as in
// /bookings/K7QM2XWA/.
type BookingAddress struct {
	Reference string `route:"reference"`
}

// The typed routes: an event's page, the fragment with its seats left,
// and a booking's page.
var (
	EventRoute   = NewRoute[EventAddress]("/events/{slug}/")
	SeatsRoute   = NewRoute[EventAddress]("/fragments/events/{slug}/seats")
	BookingRoute = NewRoute[BookingAddress]("/bookings/{reference:[A-Z0-9]+}/")
)

// homePath lists the events.
const homePath = "/"

// The names of the booking form's fields.
const (
	tierField   = "tier"
	seatsField  = "seats"
	nameField   = "name"
	emailField  = "email"
	cancelField = "cancel"
)

// mostSeats is the most seats one booking may hold.
const mostSeats = 6

// seatsInterval is how often a page asks again how many seats are left.
const seatsInterval = 5 * time.Second
