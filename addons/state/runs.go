package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Runner is a state machine, made with Machine, for Runs.
type Runner interface {
	runOn(reactions *Reactions)
}

// Runs puts the machine on the component: the component holds its state,
// takes its transitions as their events reach it, and keeps data-state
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
	if machine.timed() {
		reactions.Holds(machine.entries)
		reactions.OnStart(machine.startTimers(initial)...)
	}
	reactions.Follows(hyperscript.Set(hyperscript.Attribute(hyperscript.AttributeDataState), machine.choice))
	for _, event := range machine.events() {
		reactions.On(event, machine.taking(event))
	}
	for _, each := range machine.transitions {
		if each.transition.timer != nil {
			reactions.On(hyperscript.Listen(each.transition.timer.start).Every(), machine.waiting(each)...)
		}
	}
}

// events are the events the machine's transitions take, in the order
// they first appear.
func (machine *MachineValue[Status]) events() []hyperscript.Handler {
	var events []hyperscript.Handler
	seen := map[string]bool{}
	for _, each := range machine.transitions {
		event := each.transition.event
		if event != nil && !seen[event.HyperscriptHandler()] {
			seen[event.HyperscriptHandler()] = true
			events = append(events, event)
		}
	}
	return events
}

// taking is the command that takes the first transition for event whose
// state is the current one and whose guard holds, or does nothing.
func (machine *MachineValue[Status]) taking(event hyperscript.Handler) hyperscript.Command {
	var chain *hyperscript.IfCommand
	for _, each := range machine.transitions {
		if each.transition.event == nil || each.transition.event.HyperscriptHandler() != event.HyperscriptHandler() {
			continue
		}
		if chain == nil {
			chain = hyperscript.If(machine.test(each), machine.steps(each)...)
		} else {
			chain.ElseIf(machine.test(each), machine.steps(each)...)
		}
	}
	return chain
}

// waiting are the commands of a timed transition: note which entry into
// its state this is, wait, and take the transition only if the machine
// has not moved since.
func (machine *MachineValue[Status]) waiting(each fromTransition[Status]) []hyperscript.Command {
	entry := hyperscript.LocalVariable()
	stayed := machine.entries.Value().Equals(entry)
	return []hyperscript.Command{
		hyperscript.Set(entry, machine.entries),
		hyperscript.Wait(each.transition.timer.delay),
		hyperscript.If(stayed.And(machine.test(each)), machine.steps(each)...),
	}
}

// test is whether the machine is in the transition's state and its guard
// holds.
func (machine *MachineValue[Status]) test(each fromTransition[Status]) hyperscript.Value {
	test := machine.choice.Is(each.from).(condition).Value
	if each.transition.guard != nil {
		test = test.And(each.transition.guard)
	}
	return test
}

// steps are the commands of a transition, in the order of statecharts:
// the state left runs its Leaving commands, then the transition its Then
// commands, then the machine moves, then the state entered runs its
// Entering commands, once the page shows it, and starts its timers.
func (machine *MachineValue[Status]) steps(each fromTransition[Status]) []hyperscript.Command {
	target := each.transition.target
	var steps []hyperscript.Command
	steps = append(steps, machine.leaving[each.from]...)
	steps = append(steps, each.transition.actions...)
	if machine.timed() {
		// Each entry is counted, so a timer started by an earlier entry
		// into a state knows it is out of date.
		steps = append(steps, machine.entries.Add(1))
	}
	steps = append(steps, machine.choice.Set(target))
	steps = append(steps, machine.startTimers(target)...)
	if entering := machine.entering[target]; len(entering) > 0 {
		// The page follows the new state a moment after it is set, so
		// Entering waits for that, and can focus what the state shows.
		steps = append(steps, hyperscript.Wait(0))
		steps = append(steps, entering...)
	}
	return steps
}

// timed is whether any of the machine's transitions is timed.
func (machine *MachineValue[Status]) timed() bool {
	for _, each := range machine.transitions {
		if each.transition.timer != nil {
			return true
		}
	}
	return false
}

// startTimers start the waits of state's timed transitions.
func (machine *MachineValue[Status]) startTimers(state Status) []hyperscript.Command {
	var starts []hyperscript.Command
	for _, each := range machine.transitions {
		if each.from == state && each.transition.timer != nil {
			starts = append(starts, hyperscript.Send(each.transition.timer.start))
		}
	}
	return starts
}
