package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Runner is a state machine, made with Machine, for Runs.
type Runner interface {
	runOn(reactions *Reactions)
}

// Runs puts the machine on the component: the component holds its state,
// takes its transitions as their events rise to it, and keeps data-state
// equal to the state, for styles. The server writes the starting state,
// so the page is styled right before any script runs.
func (reactions *Reactions) Runs(machine Runner) *Reactions {
	machine.runOn(reactions)
	return reactions
}

func (machine *MachineValue[Status]) runOn(reactions *Reactions) {
	initial := machine.choice.initial
	reactions.Element().AddAttribute(machineAttribute, machine.name)
	reactions.Element().AddAttribute(stateAttribute, stateText(initial))
	reactions.Holds(machine.choice)
	reactions.Follows(hyperscript.Set(hyperscript.Attribute(hyperscript.AttributeDataState), machine.choice))
	for _, event := range machine.events() {
		reactions.On(event, machine.taking(event))
	}
}

// events are the events the machine's transitions take, in the order
// they first appear.
func (machine *MachineValue[Status]) events() []hyperscript.CustomEvent {
	var events []hyperscript.CustomEvent
	seen := map[string]bool{}
	for _, each := range machine.transitions {
		if !seen[each.transition.event.Name()] {
			seen[each.transition.event.Name()] = true
			events = append(events, each.transition.event)
		}
	}
	return events
}

// taking is the command that takes the first transition for event whose
// state is the current one and whose guard holds, or does nothing.
func (machine *MachineValue[Status]) taking(event hyperscript.CustomEvent) hyperscript.Command {
	var chain *hyperscript.IfCommand
	for _, each := range machine.transitions {
		if each.transition.event.Name() != event.Name() {
			continue
		}
		test := machine.choice.Is(each.from).(condition).Value
		if each.transition.guard != nil {
			test = test.And(each.transition.guard)
		}
		if chain == nil {
			chain = hyperscript.If(test, machine.steps(each)...)
		} else {
			chain.ElseIf(test, machine.steps(each)...)
		}
	}
	return chain
}

// steps are the commands of a transition, in the order of statecharts:
// the state left runs its Leaving commands, then the transition its Then
// commands, then the machine moves, then the state entered runs its
// Entering commands, once the page shows it.
func (machine *MachineValue[Status]) steps(each fromTransition[Status]) []hyperscript.Command {
	var steps []hyperscript.Command
	steps = append(steps, machine.leaving[each.from]...)
	steps = append(steps, each.transition.actions...)
	steps = append(steps, machine.choice.Set(each.transition.target))
	if entering := machine.entering[each.transition.target]; len(entering) > 0 {
		// The page follows the new state a moment after it is set, so
		// Entering waits for that, and can focus what the state shows.
		steps = append(steps, hyperscript.Wait(0))
		steps = append(steps, entering...)
	}
	return steps
}
