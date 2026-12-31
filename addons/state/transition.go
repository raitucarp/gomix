package state

import (
	"time"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// MachineTransition goes to a state on an event, made with Transition, or
// after a time in a state, made with TransitionAfter.
type MachineTransition[Status comparable] struct {
	event   hyperscript.Handler
	timer   *machineTimer
	target  Status
	guard   hyperscript.Expression
	actions []hyperscript.Command
	history history
	// always is whether the transition is taken without an event.
	always bool
}

// machineTimer is the wait of a transition made with TransitionAfter, and
// the event that starts it as its state is entered.
type machineTimer struct {
	delay time.Duration
	start hyperscript.CustomEvent
}

// Transition goes to target when event comes, for a machine's From: an
// event of your own from hyperscript.NewEvent, or one of the browser such
// as hyperscript.EventMouseEnter, which the component the machine runs on
// hears. The target's type is the machine's states, so a transition to a
// state of another machine does not compile.
func Transition[Status comparable](event hyperscript.Handler, target Status) MachineTransition[Status] {
	return MachineTransition[Status]{event: event, target: target}
}

// TransitionAfter goes to target once the machine has been in the state
// for delay, for a machine's From, such as a message that leaves after a
// few seconds. Leaving the state stops the wait, and entering it again
// starts a new one. Give the reader a way to stop or lengthen it, such as
// a state without the timer while the pointer or focus is on the
// component, so no one is hurried.
func TransitionAfter[Status comparable](delay time.Duration, target Status) MachineTransition[Status] {
	return MachineTransition[Status]{timer: &machineTimer{delay: delay, start: hyperscript.NewEvent()}, target: target}
}

// TransitionAlways goes to target, for a machine's From, as soon as the
// machine is in the state and the transition's When holds: as the state is
// entered, and whenever a value the test reads changes while in it, such as
// moving to full once no seat is left. Without When it is taken as soon as
// the state is entered, so the state only chooses where to go next. Of a
// state's transitions taken without an event, the first whose When holds
// is taken.
func TransitionAlways[Status comparable](target Status) MachineTransition[Status] {
	return MachineTransition[Status]{target: target, always: true}
}

// When takes the transition only while test holds, such as a flag. When
// it does not, the state's next transition for the event is tried. A
// timed transition whose test does not hold when its time comes is not
// taken.
func (transition MachineTransition[Status]) When(test hyperscript.Expression) MachineTransition[Status] {
	transition.guard = test
	return transition
}

// Then runs commands as the transition is taken: after the state it
// leaves runs its Leaving commands, and before the state it enters runs
// its Entering ones.
func (transition MachineTransition[Status]) Then(commands ...hyperscript.Command) MachineTransition[Status] {
	transition.actions = append(append([]hyperscript.Command{}, transition.actions...), commands...)
	return transition
}

// Resuming enters the target as it was left: each machine nested in it
// goes back to the state it was in when the target was last left, rather
// than its first state, as a history state does in statecharts. Their own
// nested machines start afresh; ResumingAll resumes them too. A machine
// that has not yet been left starts in its first state.
func (transition MachineTransition[Status]) Resuming() MachineTransition[Status] {
	transition.history = historyShallow
	return transition
}

// ResumingAll enters the target as it was left, at every depth: each
// machine nested in it, and each nested in those, goes back to the state
// it was in, as a deep history state does in statecharts.
func (transition MachineTransition[Status]) ResumingAll() MachineTransition[Status] {
	transition.history = historyDeep
	return transition
}

// history is how a transition enters the machines nested in its target:
// afresh, resuming their own states, or resuming every depth.
type history int

const (
	historyNone history = iota
	historyShallow
	historyDeep
)
