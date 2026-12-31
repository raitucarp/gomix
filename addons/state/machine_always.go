package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// eventless is whether any of the machine's transitions is taken without
// an event, made with TransitionAlways.
func (machine *MachineValue[Status]) eventless() bool {
	for _, each := range machine.transitions {
		if each.transition.always {
			return true
		}
	}
	return false
}

// settling gives the component the machine's eventless transitions: the
// page watches whether any can be taken, as the machine moves and as the
// values its tests read change, and when one can, the machine settles,
// taking the first whose state is the current one and whose test holds.
func (machine *MachineValue[Status]) settling(reactions *Reactions) {
	var canSettle hyperscript.Value
	var settle *hyperscript.IfCommand
	for _, each := range machine.transitions {
		if !each.transition.always {
			continue
		}
		test := machine.test(each)
		if settle == nil {
			canSettle = test
			settle = hyperscript.If(test, machine.steps(each)...)
		} else {
			canSettle = canSettle.Or(test)
			settle.ElseIf(test, machine.steps(each)...)
		}
	}
	reactions.Follows(hyperscript.If(canSettle, hyperscript.Send(machine.settle)))
	reactions.On(machine.settle, settle)
}
