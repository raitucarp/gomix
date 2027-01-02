package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   30,
		Slug:    "booking",
		Title:   "Build an event booking site",
		Summary: "Seats that count down live, a box office that never sells a seat twice, a redirect after each booking, and a ticket to scan.",
		Icon:    func() IsComponent { return LuTicket() },
		Content: bookingTutorial,
	})
}

func bookingTutorial() IsComponent {
	return Content(
		Headline("Build an event booking site"),
		Lead("Riverside Hall sells seats for its evenings. Many people may book the last seats at the same moment, a booking must never be made twice by a reload, and everyone looking at an event should see the seats go. This tutorial builds the box office that makes that true, and the pages around it."),
		Paragraph("The finished code is the module examples/tutorials/booking. Its doc.go includes htmx and the Lucide icons."),
		CodeListing(SourceFile(BookingSource, "doc.go")),

		Subheading("1. Events, tiers and money"),
		Paragraph("Money is a whole number of pence, so totals are exact. Each event sells two tiers of ticket."),
		CodeListing(SourceFile(BookingSource, "money.go")),
		CodeListing(SourceFile(BookingSource, "event.go")),
		CodeListing(SourceFile(BookingSource, "booking.go")),

		Subheading("2. A box office that never oversells"),
		Paragraph("The box office holds the events, the seats taken and the bookings behind one mutex. Book checks the seats left and takes them while holding it, so the check and the taking are one step: two people asking for the last seat at once cannot both get it."),
		CodeListing(SourceExcerpt(BookingSource, "box_office.go", "BoxOffice")),
		CodeListing(SourceExcerpt(BookingSource, "box_office.go", "BoxOffice.Book")),
		Paragraph("Cancel gives the seats back, once, however often it is asked."),
		CodeListing(SourceExcerpt(BookingSource, "box_office.go", "BoxOffice.Cancel")),
		Paragraph("A test proves it: two hundred bookings at once for eighty seats make exactly eighty bookings. Run it with go test -race, and the race detector watches every access to the box office while it does."),
		Paragraph("Each booking gets a reference from the operating system's secure random source, in letters that cannot be mistaken for each other, long enough that no one can guess another's."),
		CodeListing(SourceFile(BookingSource, "reference.go")),

		Subheading("3. Addresses"),
		Paragraph("An event's page and the fragment with its seats left take the same address, the event's slug. A booking's page is addressed by its reference, which the route only accepts in capitals and digits."),
		CodeListing(SourceFile(BookingSource, "routes_typed.go")),

		Subheading("4. Seats that count down"),
		Paragraph("SeatsLeft shows the seats left as a badge and a bar. HtmxEvery makes it ask the seats fragment again every few seconds and swap the answer in its own place, so the count falls while people book, with no reload and no script of your own."),
		CodeListing(SourceFile(BookingSource, "seats_left.go")),
		CodeListing(SourceExcerpt(BookingSource, "events_page.go", "EventCard")),
		preview(BookingSampleEventCard()),

		Subheading("5. The booking form"),
		Paragraph("The form asks for a tier as radio cards, a number of seats, a name and an email address. The server checks every field, whatever the browser let through."),
		CodeListing(SourceExcerpt(BookingSource, "draft.go", "readDraft")),
		CodeListing(SourceExcerpt(BookingSource, "booking_form.go", "BookingForm")),
		Paragraph("Sent back with problems, the form keeps what was typed and says what to fix:"),
		preview(BookingSampleForm()),

		Subheading("6. Redirect after booking"),
		Paragraph("If the booking page were the answer to the post itself, a reload would post again and book twice. So a good booking returns page.Redirect with the booking's own address, which answers with 303 See Other: the browser gets that page, which it can load as often as it likes. Had htmx sent the form, it would be told where to go in its own HX-Redirect header instead."),
		Paragraph("The event's page books on a post. A refused form, or too few seats, comes back with the status 422 and the form as it was sent."),
		CodeListing(SourceExcerpt(BookingSource, "event_page.go", "eventPage")),

		Subheading("7. The ticket"),
		Paragraph("The booking's page shows the ticket, with a QR code of the reference for the door."),
		CodeListing(SourceExcerpt(BookingSource, "booking_page.go", "Ticket")),
		preview(BookingSampleTicket()),
		Paragraph("Cancelling is a post to the same page. Boost sends the form through htmx, so Confirm asks first; without script it is a plain post."),
		CodeListing(SourceExcerpt(BookingSource, "booking_page.go", "cancelForm")),
		CodeListing(SourceExcerpt(BookingSource, "booking_page.go", "bookingPage")),

		Subheading("8. Run it"),
		CodeListing(SourceExcerpt(BookingSource, "routes.go", "Routes")),
		CodeListing(SourceFile(BookingSource, "cmd/booking/main.go")),
		CodeListing(bookingRunCommands),
		Paragraph("Open the string quartet in two windows. Book three of its last four seats in one and watch the other's count fall within seconds; then ask for two more and read why not. Reload the ticket: it is still one booking."),
	)
}
