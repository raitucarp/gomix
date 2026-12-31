package addon

import "time"

// noticeStatus is where the saved notice of the timed example is.
type noticeStatus string

// The states of the saved notice.
const (
	noticeAway    noticeStatus = "away"
	noticeShowing noticeStatus = "showing"
	noticeHeld    noticeStatus = "held"
)

func stateSavedNotice() IsComponent {
	saved, dismissed := HyperScriptNewEvent(), HyperScriptNewEvent()
	save := Button(Icon(LuSave()), Text("Save the timetable")).VariantOutline()

	notice := StateMachine(noticeAway).
		From(noticeAway, StateTransition(saved, noticeShowing)).
		From(noticeShowing,
			StateTransitionAfter(5*time.Second, noticeAway),
			StateTransition(saved, noticeShowing),
			StateTransition(HyperScriptEventMouseEnter, noticeHeld),
			StateTransition(HyperScriptEventFocusIn, noticeHeld),
			StateTransition(dismissed, noticeAway),
		).
		From(noticeHeld,
			StateTransition(HyperScriptEventMouseLeave, noticeShowing),
			StateTransition(HyperScriptEventFocusOut, noticeShowing),
			StateTransition(dismissed, noticeAway).Then(HyperScriptFocus(HyperScriptElement(save))),
		)

	region := Box(State(savedNoticeCard(notice, dismissed)).ShowsWhen(notice.IsOneOf(noticeShowing, noticeHeld)))
	region.Element().Aria("live", "polite")
	State(region).Runs(notice)

	return Stack(
		Wrap(
			State(save).OnClick(HyperScriptSend(saved).To(HyperScriptElement(region))),
			Text("State:"), State(Code()).Shows(notice),
		).Gap(2).AlignCenter(),
		region,
	).Gap(3)
}

// savedNoticeCard is the notice the saved example shows, with a button
// that dismisses it.
func savedNoticeCard(notice *StateMachineValue[noticeStatus], dismissed HyperScriptCustomEvent) IsComponent {
	return Alert(
		AlertTitle(Text("The timetable is saved.")),
		AlertDescription(Text("This notice leaves after five seconds, and stays while the pointer or focus is on it.")),
		State(Button(Text("Dismiss")).VariantGhost().SizeSm()).OnClick(notice.Send(dismissed)),
	).StatusSuccess()
}
