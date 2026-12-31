package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Runner is a state machine, made with Machine, for Runs and While.
type Runner interface {
	// nestIn makes the machine run only while another is in a state.
	nestIn(link nesting)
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
	// entered starts the machine in its first state, or with resuming,
	// in the state it was left in: what runs at once, and what runs once
	// the page shows it.
	entered(resuming history) (now []hyperscript.Command, shown []hyperscript.Command)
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
		nested.nestIn(nesting{
			activeAtStart: func() bool { return machine.isActiveAtStart() && machine.choice.initial == state },
			resumed:       func() history { return machine.resumesInto(state) },
		})
	}
	machine.regions[state] = append(machine.regions[state], machines...)
	return machine
}

// nesting is what a nested machine knows of the state it runs in.
type nesting struct {
	// activeAtStart is whether the page starts in the state.
	activeAtStart func() bool
	// resumed is the most any transition into the state resumes it.
	resumed func() history
}

func (machine *MachineValue[Status]) nestIn(link nesting) {
	machine.link = &link
	machine.choice.unsetAtStart = func() bool { return !link.activeAtStart() }
}

// isActiveAtStart is whether the machine runs as the page starts.
func (machine *MachineValue[Status]) isActiveAtStart() bool {
	return machine.link == nil || machine.link.activeAtStart()
}

// resumed is the most the machine is ever resumed: not at all, its own
// state, or its own and those nested in it.
func (machine *MachineValue[Status]) resumed() history {
	if machine.link == nil {
		return historyNone
	}
	return machine.link.resumed()
}

// resumesInto is the most that entering state resumes the machines
// nested in it: by the transitions into state, or by a deep resume of
// this machine itself.
func (machine *MachineValue[Status]) resumesInto(state Status) history {
	most := historyNone
	if machine.resumed() == historyDeep {
		most = historyDeep
	}
	for _, each := range machine.transitions {
		if each.transition.target == state && each.transition.history > most {
			most = each.transition.history
		}
	}
	return most
}

// remembers is whether the machine keeps the state it is left in, for a
// transition that resumes it.
func (machine *MachineValue[Status]) remembers() bool { return machine.resumed() != historyNone }

// nested are the machines nested in the machine's states, in order.
func (machine *MachineValue[Status]) nested() []Runner {
	var nested []Runner
	for _, state := range machine.states {
		nested = append(nested, machine.regions[state]...)
	}
	return nested
}
