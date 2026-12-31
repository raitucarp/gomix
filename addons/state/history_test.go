package state

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
)

// volumeStatus is the state of a machine nested two deep in the history
// tests.
type volumeStatus string

const (
	volumeQuiet volumeStatus = "quiet"
	volumeLoud  volumeStatus = "loud"
)

// historyPlayer is a player whose speed runs while it plays, and whose
// volume runs while the speed is fast; played resumes as resuming says.
func historyPlayer(resuming func(MachineTransition[playerStatus]) MachineTransition[playerStatus]) (player *MachineValue[playerStatus], speed *MachineValue[speedStatus], volume *MachineValue[volumeStatus], played hyperscript.CustomEvent) {
	played, stopped, faster, louder := hyperscript.NewEvent(), hyperscript.NewEvent(), hyperscript.NewEvent(), hyperscript.NewEvent()
	volume = Machine(volumeQuiet).From(volumeQuiet, Transition(louder, volumeLoud))
	speed = Machine(speedNormal).From(speedNormal, Transition(faster, speedFast)).While(speedFast, volume)
	player = Machine(playerStopped).
		From(playerStopped, resuming(Transition(played, playerPlaying))).
		From(playerPlaying, Transition(stopped, playerStopped)).
		While(playerPlaying, speed)
	return player, speed, volume, played
}

// Resuming keeps the state a nested machine is left in, and enters it
// again there, or in its first state if it was never left; the machines
// nested in it start afresh.
func TestResumingEntersWhereItWasLeft(t *testing.T) {
	player, speed, volume, played := historyPlayer(MachineTransition[playerStatus].Resuming)
	p, v, w := player.HyperscriptExpression(), speed.HyperscriptExpression(), volume.HyperscriptExpression()
	left := speed.left.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Runs(player))

	mustContain(t, features,
		// The speed keeps the state it is left in.
		`set `+left+` to `+v+` then set `+v+` to ""`,
		// Played resumes the speed, and the volume inside starts afresh.
		`on `+played.Name()+` if `+p+` is "stopped" then set `+p+` to "playing" then if `+left+` is "fast" then set `+v+` to "fast" then set `+w+` to "quiet" else set `+v+` to "normal" end end end`,
	)
	if volume.remembers() {
		t.Error("the volume is not resumed by a shallow resume, so it keeps nothing")
	}
}

// ResumingAll resumes every depth.
func TestResumingAllEntersEveryDepthWhereItWasLeft(t *testing.T) {
	player, speed, volume, _ := historyPlayer(MachineTransition[playerStatus].ResumingAll)
	v, w := speed.HyperscriptExpression(), volume.HyperscriptExpression()
	features := featuresOf(State(element.Div()).Runs(player))

	mustContain(t, features,
		`set `+volume.left.HyperscriptExpression()+` to `+w+` then set `+w+` to ""`,
		`if `+speed.left.HyperscriptExpression()+` is "fast" then set `+v+` to "fast" then if `+volume.left.HyperscriptExpression()+` is "loud" then set `+w+` to "loud" else set `+w+` to "quiet" end else set `+v+` to "normal" end`,
	)
}

// A transition that does not resume enters its nested machines afresh,
// and nothing is kept.
func TestWithoutResumingNothingIsKept(t *testing.T) {
	player, speed, _, _ := historyPlayer(func(transition MachineTransition[playerStatus]) MachineTransition[playerStatus] { return transition })
	if speed.remembers() {
		t.Error("nothing resumes the speed, so it keeps nothing")
	}
	if features := featuresOf(State(element.Div()).Runs(player)); strings.Contains(features, speed.left.HyperscriptExpression()) {
		t.Errorf("the speed's left state is written though nothing resumes it:\n%s", features)
	}
}
