package booking

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go money.go event.go booking.go reference.go box_office.go starting_events.go routes_typed.go draft.go seats_left.go events_page.go booking_form.go see_other.go event_page.go booking_page.go layout.go routes.go cmd/booking/main.go
var Source embed.FS
