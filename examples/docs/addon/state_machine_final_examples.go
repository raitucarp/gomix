package addon

// The states of the check-in example, and of the steps nested in it.
type (
	checkInStatus string
	checkInStep   string
)

const (
	checkInOpen    checkInStatus = "checking in"
	checkInBoarded checkInStatus = "boarded"
	checkInClosed  checkInStatus = "gate closed"

	checkInPassenger checkInStep = "passenger"
	checkInVehicle   checkInStep = "vehicle"
	checkInDone      checkInStep = "done"
)

func stateCheckIn() IsComponent {
	minutesLeft := StateNumber(3)
	next, back := HyperScriptNewEvent(), HyperScriptNewEvent()

	passengerNext := Button(Text("Next: the vehicle"))
	vehicleNext := Button(Text("Finish checking in"))
	boarded := Alert(AlertTitle(Text("Checked in. Board at gate 2."))).StatusSuccess()
	closed := Alert(AlertTitle(Text("The gate has closed. The next ferry leaves at 11:00."))).StatusError()
	for _, message := range []IsComponent{boarded, closed} {
		message.Element().TabIndex(-1)
	}

	steps := StateMachine(checkInPassenger).
		From(checkInPassenger, StateTransition(next, checkInVehicle)).
		From(checkInVehicle, StateTransition(next, checkInDone), StateTransition(back, checkInPassenger)).
		Final(checkInDone).
		Entering(checkInPassenger, HyperScriptFocus(HyperScriptElement(passengerNext))).
		Entering(checkInVehicle, HyperScriptFocus(HyperScriptElement(vehicleNext)))
	checkIn := StateMachine(checkInOpen).
		From(checkInOpen,
			StateTransition(steps.Finished(), checkInBoarded),
			StateTransitionAlways(checkInClosed).When(minutesLeft.Value().Equals(HyperScriptNumber(0))),
		).
		While(checkInOpen, steps).
		Entering(checkInBoarded, HyperScriptFocus(HyperScriptElement(boarded)))

	stepsShown := Box(
		State(Stack(
			Text("Step 1 of 2: one passenger, Ada Lovelace."),
			State(passengerNext).OnClick(steps.Send(next)),
		).Gap(2).AlignStart()).ShowsWhen(steps.Is(checkInPassenger)),
		State(Stack(
			Text("Step 2 of 2: one bicycle."),
			Wrap(
				State(vehicleNext).OnClick(steps.Send(next)),
				State(Button(Text("Back")).VariantGhost()).OnClick(steps.Send(back)),
			).Gap(2),
		).Gap(2).AlignStart()).ShowsWhen(steps.Is(checkInVehicle)),
	)
	outcome := Box(
		State(boarded).ShowsWhen(checkIn.Is(checkInBoarded)),
		State(closed).ShowsWhen(checkIn.Is(checkInClosed)),
	)
	outcome.Element().Aria("live", "polite")

	panel := Card(CardBody(Stack(
		Wrap(
			Text("Minutes to departure:"), State(Badge().SizeLg()).Shows(minutesLeft),
			State(Button(Text("Let a minute pass")).VariantOutline().SizeSm()).OnClick(HyperScriptIf(minutesLeft.Value().IsGreaterThan(HyperScriptNumber(0)), minutesLeft.Subtract(1))),
		).Gap(2).AlignCenter(),
		Wrap(Text("Check-in:"), State(Code()).Shows(checkIn), Text("Step:"), State(Code()).Shows(steps)).Gap(2).AlignCenter(),
		stepsShown,
		outcome,
	).Gap(4))).VariantOutline()
	return State(panel).Holds(minutesLeft).Runs(checkIn)
}
