package addon

// The states of the harbour radio example: whether it plays, how fast,
// and whether it is heard.
type (
	radioPlayback string
	radioSpeed    string
	radioSound    string
)

const (
	radioStopped radioPlayback = "stopped"
	radioPlaying radioPlayback = "playing"
	radioPaused  radioPlayback = "paused"

	radioNormal radioSpeed = "normal"
	radioFast   radioSpeed = "fast"

	radioHeard radioSound = "heard"
	radioMuted radioSound = "muted"
)

func stateHarbourRadio() IsComponent {
	played, paused, stopped := HyperScriptNewEvent(), HyperScriptNewEvent(), HyperScriptNewEvent()
	sped, muted := HyperScriptNewEvent(), HyperScriptNewEvent()
	play := Button(Icon(LuPlay()), Text("Play"))
	pause := Button(Icon(LuPause()), Text("Pause"))
	faster := Button(Icon(LuGauge()), Text("Faster")).VariantOutline()
	mute := Button(Icon(LuVolumeX()), Text("Mute")).VariantOutline()
	for _, toggle := range []IsComponent{faster, mute} {
		toggle.Element().Style(AriaPressed(BgColor(TokenPaletteSurfaceSoft)))
	}

	speed := StateMachine(radioNormal).
		From(radioNormal, StateTransition(sped, radioFast)).
		From(radioFast, StateTransition(sped, radioNormal))
	playback := StateMachine(radioStopped).
		From(radioStopped, StateTransition(played, radioPlaying)).
		From(radioPlaying, StateTransition(paused, radioPaused), StateTransition(stopped, radioStopped)).
		From(radioPaused, StateTransition(played, radioPlaying).Resuming(), StateTransition(stopped, radioStopped)).
		While(radioPlaying, speed).
		Entering(radioPlaying, HyperScriptFocus(HyperScriptElement(pause))).
		Entering(radioPaused, HyperScriptFocus(HyperScriptElement(play))).
		Entering(radioStopped, HyperScriptFocus(HyperScriptElement(play)))
	sound := StateMachine(radioHeard).
		From(radioHeard, StateTransition(muted, radioMuted)).
		From(radioMuted, StateTransition(muted, radioHeard))

	controls := Wrap(
		State(play).
			OnClick(playback.Send(played)).
			ShowsWhen(playback.IsOneOf(radioStopped, radioPaused)),
		State(pause).
			OnClick(playback.Send(paused)).
			ShowsWhen(playback.Is(radioPlaying)),
		State(Button(Icon(LuSquare()), Text("Stop")).VariantOutline()).
			OnClick(playback.Send(stopped)).
			ShowsWhen(playback.IsOneOf(radioPlaying, radioPaused)),
		State(faster).
			OnClick(speed.Send(sped)).
			ShowsWhen(speed.IsOneOf(radioNormal, radioFast)).
			Follows(HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaPressed), speed.Is(radioFast))),
		State(mute).
			OnClick(sound.Send(muted)).
			Follows(HyperScriptSet(HyperScriptAttribute(HyperScriptAttributeAriaPressed), sound.Is(radioMuted))),
	).Gap(2)

	readout := Wrap(
		Text("Playback:"), State(Code()).Shows(playback),
		Text("Speed:"), State(Code()).Shows(speed),
		Text("Sound:"), State(Code()).Shows(sound),
	).Gap(2).AlignCenter()

	panel := Card(CardBody(Stack(
		Heading(Text("Harbour radio: the shipping forecast")).SizeSm(),
		controls,
		readout,
	).Gap(3))).VariantOutline()
	panel.Element().Style(
		playback.Styles(radioPlaying, BgColor(TokenPaletteSurfaceTint)),
		sound.Styles(radioMuted, Opacity(Number(0.7))),
	)
	return State(panel).Runs(playback, sound)
}
