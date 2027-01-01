package booking

// Booking is seats held for someone at an event.
type Booking struct {
	Reference   string
	Event       Event
	Tier        Tier
	Seats       int
	Name, Email string
	Cancelled   bool
}

// Total is what the booking costs.
func (booking Booking) Total() Pence {
	return booking.Tier.Price * Pence(booking.Seats)
}
