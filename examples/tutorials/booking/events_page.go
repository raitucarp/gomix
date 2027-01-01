package booking

// eventsPage lists what is on, soonest first, each with its seats left.
func eventsPage(*Page) IsComponent {
	cards := []IsComponent{}
	for _, event := range office.Events() {
		cards = append(cards, EventCard(event, office.SeatsLeft(event.Slug)))
	}
	return Stack(
		Heading(Text("What's on")).Size2xl(),
		SimpleGrid(cards...).MinChildWidth(Rem(18)).Gap(4),
	).Gap(6)
}

// EventCard is an event in the list: when, what, the seats left and a
// link to book.
func EventCard(event Event, left int) IsComponent {
	return Card(
		CardHeader(
			StyledText(FormatDate(event.Starts).DateStyleFull().TimeStyleShort()).ToneMuted(),
			CardTitle(Text(event.Title)),
			CardDescription(Text(event.Summary)),
		),
		CardBody(SeatsLeft(event, left)),
		CardFooter(Button(Text("Book seats"), LuTicket()).AsLink(EventRoute.Href(EventAddress{Slug: event.Slug})).PaletteTeal()),
	)
}
