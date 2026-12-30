package router

// settings are how the router behaves on every page.
type settings struct {
	preload     Preload
	transitions bool
}

// defaults are the settings of an addon given no options.
func defaults() settings {
	return settings{preload: PreloadOnIntent}
}

// Option changes how the router behaves on every page.
type Option func(*settings)

// DefaultPreload says when the pages of links are fetched where no
// Preload says otherwise: PreloadOnIntent unless given.
func DefaultPreload(preload Preload) Option {
	return func(chosen *settings) { chosen.preload = preload }
}

// ViewTransitions animates each swap with the browser's view transitions:
// the old page fades into the new, and elements named with TransitionName
// move into their places. Browsers without view transitions, and readers
// who ask for reduced motion, get the swap without animation.
func ViewTransitions() Option {
	return func(chosen *settings) { chosen.transitions = true }
}
