package booking

import "strconv"

// SeatsLeft says how many of the event's seats are left, with a bar. It
// keeps itself current: every few seconds htmx asks the seats fragment
// again (HtmxEvery) and swaps the answer in its place, so the count goes
// down as other people book without anyone reloading the page.
func SeatsLeft(event Event, left int) IsComponent {
	status := Badge(Text(strconv.Itoa(left) + " of " + strconv.Itoa(event.Seats) + " seats left")).PaletteTeal()
	switch {
	case left == 0:
		status = Badge(Text("Sold out")).PaletteGray()
	case left <= 5:
		status = Badge(Text("Only " + strconv.Itoa(left) + " left")).PaletteOrange()
	}
	seats := Stack(
		status,
		Progress().Value(float64(event.Seats-left)).Max(float64(event.Seats)).AriaLabel("Seats booked").SizeSmall().PaletteTeal().Component().WFull(),
	).Gap(2).AlignStart()
	return Htmx(seats).Get(SeatsRoute.Href(EventAddress{Slug: event.Slug})).
		TriggerWith(HtmxEvery(seatsInterval)).Swap(HtmxSwapOuterHTML)
}

// seatsFragment answers the poll with the event's seats left.
func seatsFragment(fragment *Fragment) IsComponent {
	address, _ := SeatsRoute.Address(fragment)
	event, _ := office.Event(address.Slug)
	return SeatsLeft(event, office.SeatsLeft(address.Slug))
}
