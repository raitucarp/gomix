package state

import (
	"strings"
	"testing"
	"time"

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
		`live set @` + string(door.attribute()) + ` to ` + s + ` end`,
		`live set @data-state to ` + s + ` end`,
		`on ` + opened.Name() + ` if ` + s + ` is "closed" then set ` + s + ` to "open" then wait 0ms then set @aria-expanded to true` +
			` else if (` + s + ` is "locked") and ` + k + ` then set ` + s + ` to "open" then wait 0ms then set @aria-expanded to true end end`,
		`on ` + locked.Name() + ` if (` + s + ` is "closed") and ` + k + ` then set ` + s + ` to "locked" end end`,
		`on ` + closed.Name() + ` if ` + s + ` is "open" then set @aria-expanded to false then focus me then set ` + s + ` to "closed" end end`,
	}, "\n"))
	mustContain(t, holder.Render(), `data-state="closed"`, string(door.attribute())+`="closed"`)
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
	attribute := string(door.attribute())
	mustContain(t, css, `[`+attribute+`="open"]`, `:where([`+attribute+`="locked"])`)
}

// toastStatus is a set of states for the timed transition test.
type toastStatus string

const (
	toastShowing toastStatus = "showing"
	toastHeld    toastStatus = "held"
	toastGone    toastStatus = "gone"
)

// A timed transition starts its wait as its state is entered, the first
// state included, counts each entry, and is taken only if the machine has
// not moved since. Browser events take transitions too.
func TestATimedTransitionWaitsInItsState(t *testing.T) {
	toast := Machine(toastShowing).
		From(toastShowing,
			TransitionAfter(5*time.Second, toastGone),
			Transition(hyperscript.EventMouseEnter, toastHeld),
		).
		From(toastHeld, Transition(hyperscript.EventMouseLeave, toastShowing))
	start := toast.transitions[0].transition.timer.start.Name()
	s, e := toast.HyperscriptExpression(), toast.entries.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Runs(toast))

	mustContain(t, features,
		`init send `+start+` end`,
		`on mouseenter if `+s+` is "showing" then increment `+e+` by 1 then set `+s+` to "held" end end`,
		`on mouseleave if `+s+` is "held" then increment `+e+` by 1 then set `+s+` to "showing" then send `+start+` end end`,
		`on every `+start+` set gomixLocal`,
		` to `+e+` then wait 5s then if (`+e+` is gomixLocal`,
		`) and (`+s+` is "showing") then increment `+e+` by 1 then set `+s+` to "gone" end end`,
	)
}
