package theme

import (
	"github.com/raitucarp/gomix/value"
)

// DefaultTransitionDuration sets --default-transition-duration, the
// duration of the Transition utilities.
func DefaultTransitionDuration(duration value.Value) ThemeParam {
	return func(t *Theme) {
		t.AddVariable(Custom, "default-transition-duration", duration.Value())
	}
}

// DefaultTransitionTimingFunction sets
// --default-transition-timing-function, the easing of the Transition
// utilities.
func DefaultTransitionTimingFunction(easing value.Value) ThemeParam {
	return func(t *Theme) {
		t.AddVariable(Custom, "default-transition-timing-function", easing.Value())
	}
}
