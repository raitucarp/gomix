package calendar

// Unsubmitted leaves the chosen date out of forms, for components such as
// a date picker that hold a calendar and submit the date themselves.
func (calendar *RootComponent) Unsubmitted() *RootComponent {
	if parent := calendar.hiddenInputs.GetNode().Parent; parent != nil {
		parent.RemoveChild(calendar.hiddenInputs.GetNode())
	}
	return calendar
}
