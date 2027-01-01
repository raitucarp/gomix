package booking

import (
	"net/http"
	"strconv"
)

// bookingPage shows a booking as a ticket. Its address is the reference,
// so it can be got again, bookmarked or opened from the email. A post
// cancels it, once, giving its seats back.
func bookingPage(page *Page) IsComponent {
	address, _ := BookingRoute.Address(page)
	booking, found := office.Booking(address.Reference)
	if found && page.Request().Method == http.MethodPost && page.Request().FormValue(cancelField) != "" {
		booking, found = office.Cancel(address.Reference)
	}
	if !found {
		page.Response().WriteHeader(http.StatusNotFound)
		return notFound("There is no booking with that reference.")
	}
	return Stack(
		If(booking.Cancelled, Alert(AlertTitle(Text("This booking is cancelled")), AlertDescription(Text("Its seats have gone back on sale."))).StatusInfo()),
		Ticket(booking),
		If(!booking.Cancelled, cancelForm(booking)),
		Link(Text("See what else is on")).Href(homePath),
	).Gap(6).AlignStart()
}

// Ticket is the booking as it is shown at the door: the event, the seats,
// the name and a code of the reference to scan.
func Ticket(booking Booking) IsComponent {
	seats := strconv.Itoa(booking.Seats) + " × " + booking.Tier.Name
	return Card(
		CardHeader(
			StyledText(FormatDate(booking.Event.Starts).DateStyleFull().TimeStyleShort()).ToneMuted(),
			CardTitle(Text(booking.Event.Title)),
		),
		CardBody(
			Stack(
				DataList(
					DataListItem(DataListItemLabel(Text("Reference")), DataListItemValue(Code(Text(booking.Reference)))),
					DataListItem(DataListItemLabel(Text("Seats")), DataListItemValue(Text(seats))),
					DataListItem(DataListItemLabel(Text("Name")), DataListItemValue(Text(booking.Name))),
					DataListItem(DataListItemLabel(Text("Total")), DataListItemValue(Text(booking.Total().String()))),
				),
				QRCode(booking.Reference).Label("Ticket code "+booking.Reference).SizeSmall(),
			).DirectionRow().Gap(6).AlignCenter().Component().FlexWrap(),
		),
	)
}

// cancelForm is a button that cancels the booking, after asking. Boost
// sends the form through htmx, which asks first (Confirm) and then swaps
// in the page the post returns; without script it is a plain post.
func cancelForm(booking Booking) IsComponent {
	form := Form(
		Button(Text("Cancel this booking")).TypeSubmit().Name(cancelField).Value("yes").VariantOutline().PaletteRed(),
	).Action(BookingRoute.Href(BookingAddress{Reference: booking.Reference})).MethodPost()
	return Htmx(form).Boost().Confirm("Cancel the booking? Its seats go back on sale.")
}
