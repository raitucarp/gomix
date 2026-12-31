package addon

// bookingStatus is where a booking of the machine example is.
type bookingStatus string

// The states of a booking.
const (
	bookingChoosing   bookingStatus = "choosing"
	bookingConfirming bookingStatus = "confirming"
	bookingBooked     bookingStatus = "booked"
	bookingWaiting    bookingStatus = "waiting"
)

func stateBooking() IsComponent {
	seatsLeft := StateNumber(2)
	chose, confirmed, wentBack, restarted := HyperScriptNewEvent(), HyperScriptNewEvent(), HyperScriptNewEvent(), HyperScriptNewEvent()

	book := Button(Text("Book a seat on the 9:30"))
	confirm := Button(Text("Confirm"))
	another := Button(Text("Book another seat")).VariantOutline()
	restart := Button(Text("Start again")).VariantOutline()

	booking := StateMachine(bookingChoosing).
		From(bookingChoosing, StateTransition(chose, bookingConfirming)).
		From(bookingConfirming,
			StateTransition(confirmed, bookingBooked).When(seatsLeft.Value().IsGreaterThan(HyperScriptNumber(0))),
			StateTransition(confirmed, bookingWaiting),
			StateTransition(wentBack, bookingChoosing),
		).
		From(bookingBooked, StateTransition(chose, bookingConfirming)).
		From(bookingWaiting, StateTransition(restarted, bookingChoosing).Then(seatsLeft.Reset())).
		Entering(bookingChoosing, HyperScriptFocus(HyperScriptElement(book))).
		Entering(bookingConfirming, HyperScriptFocus(HyperScriptElement(confirm))).
		Entering(bookingBooked, seatsLeft.Subtract(1), HyperScriptFocus(HyperScriptElement(another))).
		Entering(bookingWaiting, HyperScriptFocus(HyperScriptElement(restart)))

	steps := Box()
	steps.Element().Aria("live", "polite")
	State(steps).Matches(booking.Cases(
		StateCase(bookingChoosing, State(book).OnClick(booking.Send(chose))),
		StateCase(bookingConfirming, Stack(
			Text("A seat on the 9:30 to the island, leaving from gate 2."),
			Wrap(
				State(confirm).OnClick(booking.Send(confirmed)),
				State(Button(Text("Back")).VariantGhost()).OnClick(booking.Send(wentBack)),
			).Gap(2),
		).Gap(3)),
		StateCase(bookingBooked, Stack(
			Alert(AlertTitle(Text("Your seat on the 9:30 is booked."))).StatusSuccess(),
			State(another).OnClick(booking.Send(chose)),
		).Gap(3).AlignStart()),
		StateCase(bookingWaiting, Stack(
			Alert(AlertTitle(Text("The 9:30 is full. You are on the waiting list."))).StatusWarning(),
			State(restart).OnClick(booking.Send(restarted)),
		).Gap(3).AlignStart()),
	))

	panel := Card(CardBody(Stack(
		Wrap(Text("Seats left:"), State(Badge().SizeLg()).Shows(seatsLeft), Text("State:"), State(Code()).Shows(booking)).Gap(2).AlignCenter(),
		steps,
	).Gap(4))).VariantOutline()
	panel.Element().Style(booking.Styles(bookingBooked, BgColor(TokenPaletteSurfaceTint)))
	return State(panel).Holds(seatsLeft).Runs(booking)
}
