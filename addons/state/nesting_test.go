package state

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
)

// The states of the player in the nesting tests, and of the machines
// nested in it.
type (
	playerStatus string
	speedStatus  string
	soundStatus  string
)

const (
	playerStopped playerStatus = "stopped"
	playerPlaying playerStatus = "playing"
	speedNormal   speedStatus  = "normal"
	speedFast     speedStatus  = "fast"
	soundOn       soundStatus  = "on"
	soundMuted    soundStatus  = "muted"
)

// A machine nested in a state starts as the state is entered, is left
// before the state is, and offers its events first; its parent takes an
// event only if it did not.
func TestANestedMachineRunsWhileItsStateIs(t *testing.T) {
	played, stopped, faster := hyperscript.NewEvent(), hyperscript.NewEvent(), hyperscript.NewEvent()
	speed := Machine(speedNormal).
		From(speedNormal, Transition(faster, speedFast)).
		From(speedFast, TransitionAfter(time.Minute, speedNormal)).
		Leaving(speedFast, hyperscript.Focus(hyperscript.Me()))
	player := Machine(playerStopped).
		From(playerStopped, Transition(played, playerPlaying)).
		From(playerPlaying, Transition(stopped, playerStopped), Transition(faster, playerStopped)).
		While(playerPlaying, speed)
	p, v, entries := player.HyperscriptExpression(), speed.HyperscriptExpression(), speed.entries.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Runs(player))

	mustContain(t, features,
		// The nested machine starts in none of its states.
		`init set `+v+` to "" end`,
		// Entering playing starts the nested machine in its first state.
		`on `+played.Name()+` if `+p+` is "stopped" then set `+p+` to "playing" then increment `+entries+` by 1 then set `+v+` to "normal" end end`,
		// Leaving playing leaves the nested machine first, running its
		// Leaving commands and stopping its timers.
		`on `+stopped.Name()+` if `+p+` is "playing" then if `+v+` is "fast" then focus me end then increment `+entries+` by 1 then set `+v+` to "" then set `+p+` to "stopped" end end`,
	)
	// The nested machine takes faster first; the player only if it did not.
	mustContain(t, features, `on `+faster.Name()+` set gomixLocal`, ` to false then if `+p+` is "playing" then if `+v+` is "normal" then increment `+entries+` by 1 then set `+v+` to "fast" then send `, ` to true end end then if not gomixLocal`)
	if speed.Is(speedNormal).(startingTruth).startsTrue() {
		t.Error("the speed starts in none of its states, as the player starts stopped")
	}
	mustContain(t, State(element.Div()).Runs(player).Render(), string(speed.attribute())+`=""`, `data-state="stopped"`)
}

// A machine nested in the state the page starts in starts in its first
// state.
func TestANestedMachineStartsWithItsState(t *testing.T) {
	speed := Machine(speedFast)
	player := Machine(playerPlaying).While(playerPlaying, speed)
	if !speed.Is(speedFast).(startingTruth).startsTrue() {
		t.Error("the speed starts fast, as the player starts playing")
	}
	mustContain(t, featuresOf(State(element.Div()).Runs(player)), `init set `+speed.HyperscriptExpression()+` to "fast" end`)
}

// Machines given together run side by side, each taking its own events,
// and with more than one, no machine owns data-state.
func TestMachinesSideBySide(t *testing.T) {
	played, muted := hyperscript.NewEvent(), hyperscript.NewEvent()
	player := Machine(playerStopped).From(playerStopped, Transition(played, playerPlaying))
	sound := Machine(soundOn).From(soundOn, Transition(muted, soundMuted))
	holder := State(element.Div()).Runs(player, sound)
	features := featuresOf(holder)

	mustContain(t, features,
		`on `+played.Name()+` if `+player.HyperscriptExpression()+` is "stopped" then set `,
		`on `+muted.Name()+` if `+sound.HyperscriptExpression()+` is "on" then set `,
	)
	rendered := holder.Render()
	mustContain(t, rendered, string(player.attribute())+`="stopped"`, string(sound.attribute())+`="on"`)
	if strings.Contains(rendered, "data-state=") {
		t.Error("data-state belongs to no machine when several run side by side")
	}
}
