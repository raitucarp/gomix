package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// MachineTransition goes to a state on an event, made with Transition.
type MachineTransition[Status comparable] struct {
	event   hyperscript.CustomEvent
	target  Status
	guard   hyperscript.Expression
	actions []hyperscript.Command
}

// Transition goes to target when event comes, for a machine's From. The
// target's type is the machine's states, so a transition to a state of
// another machine does not compile.
func Transition[Status comparable](event hyperscript.CustomEvent, target Status) MachineTransition[Status] {
	return MachineTransition[Status]{event: event, target: target}
}

// When takes the transition only while test holds, such as a flag. When
// it does not, the state's next transition for the event is tried.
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
