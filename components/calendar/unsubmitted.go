package calendar

// Unsubmitted leaves the chosen date out of forms, for components such as
// a date picker that hold a calendar and submit the date themselves.
func (calendar *RootComponent) Unsubmitted() *RootComponent {
	calendar.unsubmitted = true
	if parent := calendar.hiddenInputs.GetNode().Parent; parent != nil {
		parent.RemoveChild(calendar.hiddenInputs.GetNode())
	}
	calendar.followLanguage()
	return calendar
}
