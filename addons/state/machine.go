package state

import (
	"fmt"
	"strconv"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/styles"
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
	return &MachineValue[Status]{
		choice:   Choice(initial),
		entries:  Number(0),
		name:     hyperscript.GeneratedName("Machine"),
		entering: map[Status][]hyperscript.Command{},
		leaving:  map[Status][]hyperscript.Command{},
	}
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
	for _, transition := range transitions {
		machine.transitions = append(machine.transitions, fromTransition[Status]{from: state, transition: transition})
	}
	return machine
}

// Entering runs commands each time a transition enters state, once the
// page shows it, so they can focus an element the state shows. They do not
// run as the machine starts: the server writes the starting state, and
// focus is not taken from the reader as the page loads.
func (machine *MachineValue[Status]) Entering(state Status, commands ...hyperscript.Command) *MachineValue[Status] {
	machine.entering[state] = append(machine.entering[state], commands...)
	return machine
}

// Leaving runs commands each time the machine leaves state.
func (machine *MachineValue[Status]) Leaving(state Status, commands ...hyperscript.Command) *MachineValue[Status] {
	machine.leaving[state] = append(machine.leaving[state], commands...)
	return machine
}

// Send sends event, one of your own, from the element it runs on. The event rises to the
// component the machine runs on, so use Send inside that component; from
// elsewhere, send the event to the component with hyperscript.Send(event).To.
func (machine *MachineValue[Status]) Send(event hyperscript.CustomEvent) hyperscript.Command {
	return hyperscript.Send(event)
}

// Is is true while the machine is in state, for ShowsWhen, RendersWhen or
// a command's condition.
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
// command.
func (machine *MachineValue[Status]) HyperscriptExpression() string {
	return machine.choice.HyperscriptExpression()
}

func (machine *MachineValue[Status]) display() string { return machine.choice.display() }

// Styles styles the component the machine runs on while the machine is in
// state, through the data-state attribute Runs keeps in step.
func (machine *MachineValue[Status]) Styles(state Status, props ...styles.ApplyProp) styles.ApplyProp {
	return styles.Data(append([]styles.ApplyProp{styles.SelectorParam(machine.stateMatch(state))}, props...)...)
}

// StylesInside styles an element inside the component the machine runs
// on while the machine is in state.
func (machine *MachineValue[Status]) StylesInside(state Status, props ...styles.ApplyProp) styles.ApplyProp {
	selector := "[" + machineAttribute + "=" + strconv.Quote(machine.name) + "][" + stateAttribute + "=" + strconv.Quote(stateText(state)) + "]"
	return styles.In(append([]styles.ApplyProp{styles.SelectorParam(selector)}, props...)...)
}

// stateMatch is the data-state attribute's test for state, for Data.
func (machine *MachineValue[Status]) stateMatch(state Status) string {
	return "state=" + strconv.Quote(stateText(state))
}

// stateText is state as the data-state attribute holds it.
func stateText[Status comparable](state Status) string { return fmt.Sprint(state) }

// The attributes Runs writes on the component a machine runs on.
const (
	// stateAttribute holds the machine's state, for styles.
	stateAttribute = string(hyperscript.AttributeDataState)
	// machineAttribute names the machine, so StylesInside reads this
	// machine's state and not another's around it.
	machineAttribute = "data-machine"
)
