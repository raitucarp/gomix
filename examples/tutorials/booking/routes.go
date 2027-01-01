package booking

// Routes are the app's web parameters: the layout, the components' browser
// side (Use) and htmx, the pages, and the fragment that counts seats.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Riverside Hall"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt(homePath, PageTitle("What's on"), PageComponent(eventsPage)),
		PageAt(EventRoute.Path(), PageTitle("Book seats"), PageComponent(eventPage)),
		PageAt(BookingRoute.Path(), PageTitle("Your booking"), PageComponent(bookingPage)),
		FragmentAt(SeatsRoute.FragmentPath(), FragmentComponent(seatsFragment)),
	}
}
