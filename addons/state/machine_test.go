package state

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// doorStatus is a set of states for the machine tests.
type doorStatus string

const (
	doorClosed doorStatus = "closed"
	doorOpen   doorStatus = "open"
	doorLocked doorStatus = "locked"
)

// A machine compiles to one handler per event, which takes the first
// transition of the current state whose guard holds, running Leaving,
// Then and Entering in that order, and keeps data-state in step.
func TestAMachineTakesTransitionsInOrder(t *testing.T) {
	opened, closed, locked := hyperscript.NewEvent(), hyperscript.NewEvent(), hyperscript.NewEvent()
	hasKey := Flag(false)
	door := Machine(doorClosed).
		From(doorClosed,
			Transition(opened, doorOpen),
			Transition(locked, doorLocked).When(hasKey),
		).
		From(doorOpen, Transition(closed, doorClosed).Then(hyperscript.Focus(hyperscript.Me()))).
		From(doorLocked, Transition(opened, doorOpen).When(hasKey)).
		Entering(doorOpen, hyperscript.Set(hyperscript.Attribute(hyperscript.AttributeAriaExpanded), hyperscript.Boolean(true))).
		Leaving(doorOpen, hyperscript.Set(hyperscript.Attribute(hyperscript.AttributeAriaExpanded), hyperscript.Boolean(false)))
	s, k := door.HyperscriptExpression(), hasKey.HyperscriptExpression()
	holder := State(element.Div()).Runs(door)

	expect(t, featuresOf(holder), strings.Join([]string{
		`init set ` + s + ` to "closed" end`,
		`live set @data-state to ` + s + ` end`,
		`on ` + opened.Name() + ` if ` + s + ` is "closed" then set ` + s + ` to "open" then wait 0ms then set @aria-expanded to true` +
			` else if (` + s + ` is "locked") and ` + k + ` then set ` + s + ` to "open" then wait 0ms then set @aria-expanded to true end end`,
		`on ` + locked.Name() + ` if (` + s + ` is "closed") and ` + k + ` then set ` + s + ` to "locked" end end`,
		`on ` + closed.Name() + ` if ` + s + ` is "open" then set @aria-expanded to false then focus me then set ` + s + ` to "closed" end end`,
	}, "\n"))
	mustContain(t, holder.Render(), `data-state="closed"`, `data-machine="gomixMachine`)
}

// Entering does not run as the machine starts, so a page does not move
// focus as it loads.
func TestAMachineDoesNotEnterItsStartingState(t *testing.T) {
	door := Machine(doorOpen).Entering(doorOpen, hyperscript.Focus(hyperscript.Me()))
	if features := featuresOf(State(element.Div()).Runs(door)); strings.Contains(features, "focus") {
		t.Errorf("the starting state's Entering ran as the machine started:\n%s", features)
	}
}

// A machine's state is read like a choice: Is knows its starting truth,
// and Shows writes the starting state.
func TestAMachineIsReadLikeAChoice(t *testing.T) {
	door := Machine(doorClosed)
	if !door.Is(doorClosed).(startingTruth).startsTrue() || door.Is(doorOpen).(startingTruth).startsTrue() {
		t.Error("the door starts closed")
	}
	if !door.IsOneOf(doorOpen, doorClosed).(startingTruth).startsTrue() || door.IsOneOf(doorOpen, doorLocked).(startingTruth).startsTrue() {
		t.Error("IsOneOf knows whether the door starts in one of its states")
	}
	s := door.HyperscriptExpression()
	expect(t, door.IsOneOf(doorOpen, doorLocked).HyperscriptExpression(), `(`+s+` is "open") or (`+s+` is "locked")`)
	mustContain(t, State(element.Output()).Shows(door).Render(), ">closed</output>")
	mustContain(t, State(element.Div()).ShowsWhen(door.Is(doorOpen)).Render(), `hidden=""`)
}

// Styles and StylesInside are typed variants of the machine's states.
func TestAMachineStylesItsStates(t *testing.T) {
	door := Machine(doorClosed)
	panel := element.Div()
	panel.Element().Style(door.Styles(doorOpen, styles.Hidden()), door.StylesInside(doorLocked, styles.Hidden()))
	css := components.ExtractCSS(panel)
	mustContain(t, css, `[data-state="open"]`, `:where([data-machine="`+door.name+`"][data-state="locked"])`)
}
