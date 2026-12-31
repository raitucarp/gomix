package state

import (
	"fmt"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// Final marks states in which the machine is done, final states in the
// words of statecharts. Entering one sends Finished, once the page shows
// it, so a machine around this one can move on, such as a form's steps
// ending in sent. A final state has no transitions of its own.
func (machine *MachineValue[Status]) Final(states ...Status) *MachineValue[Status] {
	for _, state := range states {
		machine.note(state)
		if !machine.isFinal(state) {
			machine.finals = append(machine.finals, state)
		}
	}
	return machine
}

// Finished is the event the machine sends as it enters a final state,
// for a transition of the machine it is nested in, or any handler on the
// component it runs on.
func (machine *MachineValue[Status]) Finished() hyperscript.CustomEvent { return machine.finished }

// IsFinished is true while the machine is in a final state, such as for
// a When that waits for machines side by side to finish together.
func (machine *MachineValue[Status]) IsFinished() hyperscript.Expression {
	return machine.choice.IsOneOf(machine.finals...)
}

// isFinal is whether state is one of the machine's final states.
func (machine *MachineValue[Status]) isFinal(state Status) bool {
	for _, final := range machine.finals {
		if final == state {
			return true
		}
	}
	return false
}

// requireFinalStatesEnd panics when a final state has transitions of its
// own: a machine in a final state is done.
func (machine *MachineValue[Status]) requireFinalStatesEnd() {
	for _, each := range machine.transitions {
		if machine.isFinal(each.from) {
			panic(fmt.Sprintf("state: %v is a final state of its machine, so it has no transitions of its own", each.from))
		}
	}
}
