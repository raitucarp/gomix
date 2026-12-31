package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Runs puts machines on the component: the component holds their states,
// takes their transitions as their events reach it, and keeps an
// attribute equal to each one's state, for styles. Machines given
// together run side by side, each taking the events it has transitions
// for. With one machine, data-state holds its state too, as components
// are styled by.
//
// The server writes the starting states, so the page is styled right
// before any script runs.
func (reactions *Reactions) Runs(machines ...Runner) *Reactions {
	for _, machine := range machines {
		machine.runningOn(reactions)
		if len(machines) == 1 {
			machine.mirror(reactions, hyperscript.AttributeDataState)
		}
		for _, event := range machine.events() {
			reactions.On(event, machine.handling(event, nil)...)
		}
	}
	return reactions
}

func (machine *MachineValue[Status]) runningOn(reactions *Reactions) {
	machine.requireFinalStatesEnd()
	reactions.Holds(machine.choice)
	if machine.remembers() {
		reactions.Holds(machine.left)
	}
	machine.mirror(reactions, machine.attribute())
	if machine.timed() {
		reactions.Holds(machine.entries)
		if machine.isActiveAtStart() {
			reactions.OnStart(machine.startTimers(machine.choice.initial)...)
		}
		for _, each := range machine.transitions {
			if each.transition.timer != nil {
				reactions.On(hyperscript.Listen(each.transition.timer.start).Every(), machine.waiting(each)...)
			}
		}
	}
	if machine.eventless() {
		machine.settling(reactions)
	}
	for _, nested := range machine.nested() {
		nested.runningOn(reactions)
	}
}

func (machine *MachineValue[Status]) mirror(reactions *Reactions, attribute hyperscript.AttributeName) {
	reactions.Element().AddAttribute(string(attribute), machine.display())
	reactions.Follows(hyperscript.Set(hyperscript.Attribute(attribute), machine.choice))
}
