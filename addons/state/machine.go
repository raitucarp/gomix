package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
)

// MachineValue is a state machine kept on the page: a set of states, a Go
// type such as string constants, and the transitions between them, each
// taken on an event. It is always in exactly one state, and changes only
// through its transitions, so a component cannot reach a state its
// design does not allow, such as a dialog both opening and closing.
type MachineValue[Status comparable] struct {
	choice      *ChoiceValue[Status]
	entries     *NumberValue
	name        string
	transitions []fromTransition[Status]
	entering    map[Status][]hyperscript.Command
	leaving     map[Status][]hyperscript.Command
	regions     map[Status][]Runner
	// states are the states the machine was told of, in the order it was
	// told, so what it writes for them comes out the same each time.
	states []Status
	// link, given when the machine is nested in another's state, is what
	// it knows of that state.
	link *nesting
	// left is the state the machine was last left in, for a transition
	// that resumes it.
	left *ChoiceValue[Status]
	// finals are the states in which the machine is done.
	finals []Status
	// finished is sent as the machine enters a final state.
	finished hyperscript.CustomEvent
	// settle asks the machine to take a transition without an event.
	settle hyperscript.CustomEvent
}

// fromTransition is a transition and the state it leaves.
type fromTransition[Status comparable] struct {
	from       Status
	transition MachineTransition[Status]
}

// Machine keeps a state machine on the page, starting in initial. From
// gives each state its transitions; Runs puts the machine on a
// component.
func Machine[Status comparable](initial Status) *MachineValue[Status] {
	machine := &MachineValue[Status]{
		choice:   Choice(initial),
		entries:  Number(0),
		name:     hyperscript.GeneratedName("Machine"),
		entering: map[Status][]hyperscript.Command{},
		leaving:  map[Status][]hyperscript.Command{},
		regions:  map[Status][]Runner{},
		left:     Choice(initial),
		finished: hyperscript.NewEvent(),
		settle:   hyperscript.NewEvent(),
	}
	machine.left.unsetAtStart = func() bool { return true }
	machine.note(initial)
	return machine
}

// AcrossPage keeps the machine's state in the page-wide store, so it
// outlives the router swapping pages.
func (machine *MachineValue[Status]) AcrossPage() *MachineValue[Status] {
	machine.choice.AcrossPage()
	return machine
}

// From gives state its transitions. When an event comes, the first of the
// current state's transitions for it whose When holds is taken, in the
// order given; an event no transition of the current state takes is
// ignored.
func (machine *MachineValue[Status]) From(state Status, transitions ...MachineTransition[Status]) *MachineValue[Status] {
	machine.note(state)
	for _, transition := range transitions {
		machine.note(transition.target)
		machine.transitions = append(machine.transitions, fromTransition[Status]{from: state, transition: transition})
	}
	return machine
}

// Entering runs commands each time a transition enters state, once the
// page shows it, so they can focus an element the state shows. They do not
// run as the machine starts: the server writes the starting state, and
// focus is not taken from the reader as the page loads.
func (machine *MachineValue[Status]) Entering(state Status, commands ...hyperscript.Command) *MachineValue[Status] {
	machine.note(state)
	machine.entering[state] = append(machine.entering[state], commands...)
	return machine
}

// Leaving runs commands each time the machine leaves state.
func (machine *MachineValue[Status]) Leaving(state Status, commands ...hyperscript.Command) *MachineValue[Status] {
	machine.note(state)
	machine.leaving[state] = append(machine.leaving[state], commands...)
	return machine
}

// note keeps state among the machine's states, once.
func (machine *MachineValue[Status]) note(state Status) {
	for _, known := range machine.states {
		if known == state {
			return
		}
	}
	machine.states = append(machine.states, state)
}

// Send sends event, one of your own, from the element it runs on. The
// event rises to the component the machine runs on, so use Send inside
// that component; from elsewhere, send the event to the component with
// hyperscript.Send(event).To.
func (machine *MachineValue[Status]) Send(event hyperscript.CustomEvent) hyperscript.Command {
	return hyperscript.Send(event)
}

// Is is true while the machine is in state, for ShowsWhen, RendersWhen or
// a command's condition. A machine nested in another's state is in none
// of its states while that state is left.
func (machine *MachineValue[Status]) Is(state Status) hyperscript.Expression {
	return machine.choice.Is(state)
}

// IsOneOf is true while the machine is in any of states.
func (machine *MachineValue[Status]) IsOneOf(states ...Status) hyperscript.Expression {
	return machine.choice.IsOneOf(states...)
}

// Cases gives each state the component shown while the machine is in it,
// for Matches.
func (machine *MachineValue[Status]) Cases(cases ...MatchCase[Status]) *Matching[Status] {
	return machine.choice.Cases(cases...)
}

// HyperscriptExpression reads the machine's state, for Shows or any
// command. It is empty while a nested machine's state is left.
func (machine *MachineValue[Status]) HyperscriptExpression() string {
	return machine.choice.HyperscriptExpression()
}

func (machine *MachineValue[Status]) display() string { return machine.choice.display() }

// inState is whether the machine is in state, as the page reads it.
func (machine *MachineValue[Status]) inState(state Status) hyperscript.Value {
	return machine.choice.Value().Equals(hyperscript.Json(state))
}
