package state

import "github.com/raitucarp/gomix/addons/hyperscript"

func (machine *MachineValue[Status]) events() []hyperscript.Handler {
	var events []hyperscript.Handler
	seen := map[string]bool{}
	add := func(event hyperscript.Handler) {
		if !seen[event.HyperscriptHandler()] {
			seen[event.HyperscriptHandler()] = true
			events = append(events, event)
		}
	}
	for _, each := range machine.transitions {
		if each.transition.event != nil {
			add(each.transition.event)
		}
	}
	for _, nested := range machine.nested() {
		for _, event := range nested.events() {
			add(event)
		}
	}
	return events
}

func (machine *MachineValue[Status]) takes(event hyperscript.Handler) bool {
	for _, each := range machine.transitions {
		if isEvent(each.transition.event, event) {
			return true
		}
	}
	for _, nested := range machine.nested() {
		if nested.takes(event) {
			return true
		}
	}
	return false
}

// isEvent is whether a transition's event, if it has one, is event.
func isEvent(own hyperscript.Handler, event hyperscript.Handler) bool {
	return own != nil && own.HyperscriptHandler() == event.HyperscriptHandler()
}

// handling offers event first to the machines nested in the current
// state, then, if none of them took it, takes the first of the current
// state's transitions for it whose guard holds. Taken, when given, is set
// when a transition is taken here or inside.
func (machine *MachineValue[Status]) handling(event hyperscript.Handler, taken *hyperscript.Place) []hyperscript.Command {
	var commands []hyperscript.Command
	var insideTaken []hyperscript.Place
	for _, state := range machine.states {
		var inside []hyperscript.Command
		for _, nested := range machine.regions[state] {
			if !nested.takes(event) {
				continue
			}
			nestedTaken := hyperscript.LocalVariable()
			insideTaken = append(insideTaken, nestedTaken)
			commands = append(commands, hyperscript.Set(nestedTaken, hyperscript.Boolean(false)))
			inside = append(inside, nested.handling(event, &nestedTaken)...)
		}
		if len(inside) > 0 {
			commands = append(commands, hyperscript.If(machine.inState(state), inside...))
		}
	}
	if own := machine.choosing(event, taken); own != nil {
		if len(insideTaken) == 0 {
			commands = append(commands, own)
		} else {
			commands = append(commands, hyperscript.If(hyperscript.Not(anyOf(insideTaken)), own))
		}
	}
	if taken != nil && len(insideTaken) > 0 {
		commands = append(commands, hyperscript.If(anyOf(insideTaken), hyperscript.Set(*taken, hyperscript.Boolean(true))))
	}
	return commands
}

// choosing takes the first of the current state's own transitions for
// event whose guard holds, or does nothing.
func (machine *MachineValue[Status]) choosing(event hyperscript.Handler, taken *hyperscript.Place) hyperscript.Command {
	var chain *hyperscript.IfCommand
	for _, each := range machine.transitions {
		if !isEvent(each.transition.event, event) {
			continue
		}
		steps := machine.steps(each)
		if taken != nil {
			steps = append(steps, hyperscript.Set(*taken, hyperscript.Boolean(true)))
		}
		if chain == nil {
			chain = hyperscript.If(machine.test(each), steps...)
		} else {
			chain.ElseIf(machine.test(each), steps...)
		}
	}
	if chain == nil {
		return nil
	}
	return chain
}

// anyOf is true while any of places is.
func anyOf(places []hyperscript.Place) hyperscript.Value {
	any := places[0].Value
	for _, place := range places[1:] {
		any = any.Or(place)
	}
	return any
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
	test := machine.inState(each.from)
	if each.transition.guard != nil {
		test = test.And(each.transition.guard)
	}
	return test
}
