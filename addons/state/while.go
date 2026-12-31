package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Runner is a state machine, made with Machine, for Runs and While.
type Runner interface {
	// nestIn makes the machine run only while another is in a state,
	// which activeAtStart says whether the page starts in.
	nestIn(activeAtStart func() bool)
	// runningOn gives the component the machine's values, attributes and
	// timers, and those of the machines nested in it.
	runningOn(reactions *Reactions)
	// mirror keeps attribute equal to the machine's state.
	mirror(reactions *Reactions, attribute hyperscript.AttributeName)
	// events are the events the machine and those nested in it take.
	events() []hyperscript.Handler
	// takes is whether the machine or one nested in it takes event.
	takes(event hyperscript.Handler) bool
	// handling takes event, setting taken when a transition is taken.
	handling(event hyperscript.Handler, taken *hyperscript.Place) []hyperscript.Command
	// exiting leaves the machine's state and those nested in it.
	exiting() []hyperscript.Command
	// entered starts the machine in its first state: what runs at once,
	// and what runs once the page shows it.
	entered() (now []hyperscript.Command, shown []hyperscript.Command)
}

// While runs machines only while this machine is in state: a nested
// state, in the words of statecharts, whose own states have their own Go
// type. Entering state starts each machine in its first state, and
// leaving state leaves theirs, innermost first, and stops their timers.
// While the state is left, they are in none of their states.
//
// Machines given together run side by side, parallel regions in the
// words of statecharts: each is in one of its states at once, and an event
// is offered to each, in the order given. An event goes first to the
// machines inside, and this machine takes it only if none of them did.
//
// Give a machine its nested machines before reading their states with Is,
// so the server knows which of them the page starts in.
func (machine *MachineValue[Status]) While(state Status, machines ...Runner) *MachineValue[Status] {
	machine.note(state)
	for _, nested := range machines {
		nested.nestIn(func() bool { return machine.isActiveAtStart() && machine.choice.initial == state })
	}
	machine.regions[state] = append(machine.regions[state], machines...)
	return machine
}

func (machine *MachineValue[Status]) nestIn(activeAtStart func() bool) {
	machine.activeAtStart = activeAtStart
	machine.choice.unsetAtStart = func() bool { return !activeAtStart() }
}

// isActiveAtStart is whether the machine runs as the page starts.
func (machine *MachineValue[Status]) isActiveAtStart() bool {
	return machine.activeAtStart == nil || machine.activeAtStart()
}

// nested are the machines nested in the machine's states, in order.
func (machine *MachineValue[Status]) nested() []Runner {
	var nested []Runner
	for _, state := range machine.states {
		nested = append(nested, machine.regions[state]...)
	}
	return nested
}
