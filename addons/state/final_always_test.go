package state

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
)

// The states of the form in the final state tests, and of the steps
// nested in it.
type (
	formStatus string
	stepStatus string
)

const (
	formEditing formStatus = "editing"
	formSent    formStatus = "sent"
	stepName    stepStatus = "name"
	stepAddress stepStatus = "address"
	stepDone    stepStatus = "done"
)

// Entering a final state sends the machine's Finished once the page shows
// it, and the machine around it can take a transition on it.
func TestAFinalStateSendsFinished(t *testing.T) {
	next := hyperscript.NewEvent()
	steps := Machine(stepName).
		From(stepName, Transition(next, stepAddress)).
		From(stepAddress, Transition(next, stepDone)).
		Final(stepDone)
	form := Machine(formEditing).
		From(formEditing, Transition(steps.Finished(), formSent)).
		While(formEditing, steps)
	f, s := form.HyperscriptExpression(), steps.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Runs(form))

	mustContain(t, features,
		`if `+s+` is "address" then set `+s+` to "done" then wait 0ms then send `+steps.Finished().Name()+` then set gomixLocal`,
		`on `+steps.Finished().Name()+` if `+f+` is "editing" then set `+s+` to "" then set `+f+` to "sent" end end`,
	)
	expect(t, steps.IsFinished().HyperscriptExpression(), s+` is "done"`)
}

// A final state with transitions of its own is a mistake the server
// refuses to write.
func TestAFinalStateHasNoTransitions(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a final state with a transition was written")
		}
	}()
	steps := Machine(stepName).Final(stepDone).From(stepDone, Transition(hyperscript.NewEvent(), stepName))
	State(element.Div()).Runs(steps)
}

// A transition taken without an event is watched: the page asks the
// machine to settle as soon as the state and its test hold, and the
// machine takes the first that does. Entering commands run only if the
// machine is still in their state once the page shows it.
func TestATransitionWithoutAnEvent(t *testing.T) {
	booked := hyperscript.NewEvent()
	seatsLeft := Number(1)
	noSeats := seatsLeft.Value().Equals(hyperscript.Number(0))
	booking := Machine(bookingOpen).
		From(bookingOpen, TransitionAlways(bookingFull).When(noSeats), Transition(booked, bookingChecking)).
		From(bookingChecking, TransitionAlways(bookingFull).When(noSeats), TransitionAlways(bookingOpen)).
		Entering(bookingChecking, hyperscript.Focus(hyperscript.Me()))
	b, n := booking.HyperscriptExpression(), seatsLeft.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Holds(seatsLeft).Runs(booking))

	mustContain(t, features,
		`live if (((`+b+` is "open") and (`+n+` is 0)) or ((`+b+` is "checking") and (`+n+` is 0))) or (`+b+` is "checking") then send `+booking.settle.Name()+` end end`,
		`on `+booking.settle.Name()+` if (`+b+` is "open") and (`+n+` is 0) then set `+b+` to "full" else if (`+b+` is "checking") and (`+n+` is 0) then set `+b+` to "full" else if `+b+` is "checking" then set `+b+` to "open" end end`,
		`on `+booked.Name()+` if `+b+` is "open" then set `+b+` to "checking" then wait 0ms then if `+b+` is "checking" then focus me end end end`,
	)
	if strings.Contains(featuresOf(State(element.Div()).Runs(Machine(bookingOpen))), "live if") {
		t.Error("a machine without transitions taken without an event watches nothing")
	}
}

// bookingStatus is a set of states for the eventless test.
type bookingStatus string

const (
	bookingOpen     bookingStatus = "open"
	bookingChecking bookingStatus = "checking"
	bookingFull     bookingStatus = "full"
)
