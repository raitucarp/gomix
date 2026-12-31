package state

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/styles"
)

// Styles styles the component the machine runs on while the machine is in
// state, through the attribute Runs keeps equal to the machine's state.
func (machine *MachineValue[Status]) Styles(state Status, props ...styles.ApplyProp) styles.ApplyProp {
	match := strings.TrimPrefix(string(machine.attribute()), dataPrefix) + "=" + strconv.Quote(stateText(state))
	return styles.Data(append([]styles.ApplyProp{styles.SelectorParam(match)}, props...)...)
}

// StylesInside styles an element inside the component the machine runs
// on while the machine is in state.
func (machine *MachineValue[Status]) StylesInside(state Status, props ...styles.ApplyProp) styles.ApplyProp {
	selector := "[" + string(machine.attribute()) + "=" + strconv.Quote(stateText(state)) + "]"
	return styles.In(append([]styles.ApplyProp{styles.SelectorParam(selector)}, props...)...)
}

// attribute is the data attribute that holds the machine's state on the
// component it runs on, named for the machine, so machines side by side
// or one inside another each keep their own.
func (machine *MachineValue[Status]) attribute() hyperscript.AttributeName {
	return hyperscript.AttributeName(dataPrefix + strings.ToLower(machine.name))
}

// dataPrefix begins the name of every data attribute.
const dataPrefix = "data-"

// stateText is state as the attributes hold it.
func stateText[Status comparable](state Status) string { return fmt.Sprint(state) }
