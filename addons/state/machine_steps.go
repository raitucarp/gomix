package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// steps are the commands of a transition, in the order of statecharts:
// the machines nested in the state left are left, innermost first, and
// the state runs its Leaving commands; then the transition runs its Then
// commands; then the machine moves, the machines nested in the state
// entered start in their first states, and, once the page shows it, the
// state and those it starts run their Entering commands.
func (machine *MachineValue[Status]) steps(each fromTransition[Status]) []hyperscript.Command {
	target := each.transition.target
	var steps []hyperscript.Command
	steps = append(steps, machine.leavingState(each.from)...)
	steps = append(steps, each.transition.actions...)
	now, shown := machine.enteringState(target, each.transition.history)
	steps = append(steps, now...)
	return append(steps, afterShown(shown)...)
}

// leavingState leaves the machines nested in state, then runs state's
// Leaving commands.
func (machine *MachineValue[Status]) leavingState(state Status) []hyperscript.Command {
	var commands []hyperscript.Command
	for _, nested := range machine.regions[state] {
		commands = append(commands, nested.exiting()...)
	}
	return append(commands, machine.leaving[state]...)
}

// enteringState moves the machine to state and starts its timers and the
// machines nested in it, afresh or resuming them: what runs at once, and
// what runs once the page shows it.
func (machine *MachineValue[Status]) enteringState(state Status, resuming history) (now []hyperscript.Command, shown []hyperscript.Command) {
	if machine.timed() {
		// Each entry is counted, so a timer started by an earlier entry
		// into a state knows it is out of date.
		now = append(now, machine.entries.Add(1))
	}
	now = append(now, machine.choice.Set(state))
	now = append(now, machine.startTimers(state)...)
	shown = append(shown, machine.shownIn(state)...)
	for _, nested := range machine.regions[state] {
		nestedNow, nestedShown := nested.entered(resuming)
		now = append(now, nestedNow...)
		shown = append(shown, nestedShown...)
	}
	return now, shown
}

func (machine *MachineValue[Status]) entered(resuming history) (now []hyperscript.Command, shown []hyperscript.Command) {
	initial := machine.choice.initial
	if resuming == historyNone || !machine.remembers() {
		return machine.enteringState(initial, historyNone)
	}
	inner := historyNone
	if resuming == historyDeep {
		inner = historyDeep
	}
	// The state it was left in is known only on the page, so each state
	// it could be in is a branch, and a machine never left starts in its
	// first state.
	var resume, show *hyperscript.IfCommand
	add := func(chain **hyperscript.IfCommand, test hyperscript.Expression, commands []hyperscript.Command) {
		if *chain == nil {
			*chain = hyperscript.If(test, commands...)
		} else {
			(*chain).ElseIf(test, commands...)
		}
	}
	var initialNow []hyperscript.Command
	for _, state := range machine.states {
		stateNow, stateShown := machine.enteringState(state, inner)
		if state == initial {
			initialNow = stateNow
		} else {
			add(&resume, machine.left.Value().Equals(hyperscript.Json(state)), stateNow)
		}
		if len(stateShown) > 0 {
			add(&show, machine.inState(state), stateShown)
		}
	}
	if resume == nil {
		now = initialNow
	} else {
		now = []hyperscript.Command{resume.Else(initialNow...)}
	}
	if show != nil {
		shown = []hyperscript.Command{show}
	}
	return now, shown
}

func (machine *MachineValue[Status]) exiting() []hyperscript.Command {
	var commands []hyperscript.Command
	var chain *hyperscript.IfCommand
	for _, state := range machine.states {
		leaving := machine.leavingState(state)
		if len(leaving) == 0 {
			continue
		}
		if chain == nil {
			chain = hyperscript.If(machine.inState(state), leaving...)
		} else {
			chain.ElseIf(machine.inState(state), leaving...)
		}
	}
	if chain != nil {
		commands = append(commands, chain)
	}
	if machine.timed() {
		commands = append(commands, machine.entries.Add(1))
	}
	if machine.remembers() {
		commands = append(commands, machine.left.set(machine.choice))
	}
	return append(commands, machine.choice.unset())
}

// shownIn are the commands that run once the page shows state: its
// Entering commands, then Finished for a final state. A machine with
// transitions taken without an event may leave the state before the page
// shows it, so they run only while it is still in it.
func (machine *MachineValue[Status]) shownIn(state Status) []hyperscript.Command {
	shown := append([]hyperscript.Command{}, machine.entering[state]...)
	if machine.isFinal(state) {
		shown = append(shown, hyperscript.Send(machine.finished))
	}
	if len(shown) > 0 && machine.eventless() {
		return []hyperscript.Command{hyperscript.If(machine.inState(state), shown...)}
	}
	return shown
}

// afterShown runs commands once the page shows a new state: the page
// follows a state a moment after it is set, so they wait for that, and
// can focus what the state shows.
func afterShown(commands []hyperscript.Command) []hyperscript.Command {
	if len(commands) == 0 {
		return nil
	}
	return append([]hyperscript.Command{hyperscript.Wait(0)}, commands...)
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
