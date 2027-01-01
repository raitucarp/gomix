package booking

import (
	"errors"
	"slices"
	"sync"
)

// The reasons a booking is refused.
var (
	errNoSuchEvent = errors.New("that event is not on")
	errNotEnough   = errors.New("not enough seats are left")
)

// BoxOffice holds every event and every booking. One mutex guards them,
// so checking the seats left and taking them is one step: two people
// booking the last seat at once cannot both get it.
type BoxOffice struct {
	mutex    sync.Mutex
	events   []Event
	taken    map[string]int
	bookings map[string]*Booking
}

// NewBoxOffice opens the box office for the events.
func NewBoxOffice(events []Event) *BoxOffice {
	return &BoxOffice{events: events, taken: map[string]int{}, bookings: map[string]*Booking{}}
}

// Events are the events, soonest first.
func (office *BoxOffice) Events() []Event {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	events := slices.Clone(office.events)
	slices.SortFunc(events, func(first, second Event) int { return first.Starts.Compare(second.Starts) })
	return events
}

// Event is the event at the slug, if there is one.
func (office *BoxOffice) Event(slug string) (Event, bool) {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	return office.event(slug)
}

// event finds the event; the caller holds the mutex.
func (office *BoxOffice) event(slug string) (Event, bool) {
	index := slices.IndexFunc(office.events, func(event Event) bool { return event.Slug == slug })
	if index < 0 {
		return Event{}, false
	}
	return office.events[index], true
}

// SeatsLeft is how many seats of the event are not booked.
func (office *BoxOffice) SeatsLeft(slug string) int {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	event, _ := office.event(slug)
	return event.Seats - office.taken[slug]
}

// Book holds the seats the draft asks for, if that many are left, and
// gives back the booking with a new reference.
func (office *BoxOffice) Book(slug string, draft Draft) (Booking, error) {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	event, found := office.event(slug)
	if !found {
		return Booking{}, errNoSuchEvent
	}
	if event.Seats-office.taken[slug] < draft.Seats {
		return Booking{}, errNotEnough
	}
	booking := &Booking{Reference: newReference(), Event: event, Tier: draft.Tier, Seats: draft.Seats, Name: draft.Name, Email: draft.Email}
	for office.bookings[booking.Reference] != nil {
		booking.Reference = newReference()
	}
	office.taken[slug] += booking.Seats
	office.bookings[booking.Reference] = booking
	return *booking, nil
}

// Booking is the booking with the reference, if there is one.
func (office *BoxOffice) Booking(reference string) (Booking, bool) {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	booking, found := office.bookings[reference]
	if !found {
		return Booking{}, false
	}
	return *booking, true
}

// Cancel gives the booking's seats back, once, and gives back the booking.
func (office *BoxOffice) Cancel(reference string) (Booking, bool) {
	office.mutex.Lock()
	defer office.mutex.Unlock()
	booking, found := office.bookings[reference]
	if !found {
		return Booking{}, false
	}
	if !booking.Cancelled {
		booking.Cancelled = true
		office.taken[booking.Event.Slug] -= booking.Seats
	}
	return *booking, true
}
