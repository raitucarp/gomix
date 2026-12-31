package router

// TransitionName names the element for view transitions: when the page
// on show and the next one each hold an element of that name, the swap
// moves one into the other instead of fading. A name is used once a page.
// It takes effect with ViewTransitions.
func (navigation *Navigation) TransitionName(name string) *Navigation {
	return navigation.set("data-router-transition", name)
}
