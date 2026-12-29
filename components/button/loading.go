package button

// Loading shows a spinner and makes the button busy and disabled until
// the page renders it again. Without LoadingText the spinner covers the
// label, so the button keeps its size.
func (button *RootComponent) Loading() *RootComponent {
	button.loading = true
	button.render()
	return button
}

// LoadingText replaces the label with text while the button is loading.
func (button *RootComponent) LoadingText(text string) *RootComponent {
	button.loadingText = text
	button.render()
	return button
}

// SpinnerPlacement puts the spinner before or after the loading text.
func (button *RootComponent) SpinnerPlacement(placement SpinnerPlacement) *RootComponent {
	button.spinnerPlacement = placement
	button.render()
	return button
}
