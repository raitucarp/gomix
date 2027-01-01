package checkbox_indicator

import (
	"github.com/raitucarp/gomix/styles"
	"strings"
)

// The selectors of the checkbox indicator's states: its own data-state or
// data-disabled, or the state of a native checkbox right before it.
var (
	checkedSelectors       = []string{`[data-state="checked"]`, `:checked:not(:indeterminate) + *`}
	indeterminateSelectors = []string{`[data-state="indeterminate"]`, `:indeterminate + *`}
	disabledSelectors      = []string{`[data-disabled]`, `:disabled + *`}
	// focusSelectors match while a native input right before has keyboard
	// focus, so the drawn mark shows the focus ring the input cannot.
	focusSelectors = []string{`:focus-visible + *`}
)

// whenIn applies props to the checkbox indicator while it matches any of
// selectors.
func whenIn(selectors []string, props ...styles.ApplyProp) styles.ApplyProp {
	return styles.Is(append([]styles.ApplyProp{styles.SelectorParam(strings.Join(selectors, ", "))}, props...)...)
}

// whenMarked applies props to the checkbox indicator while it is checked or
// indeterminate.
func whenMarked(props ...styles.ApplyProp) styles.ApplyProp {
	return whenIn(append(append([]string{}, checkedSelectors...), indeterminateSelectors...), props...)
}

// whenParentIn applies props to a part while the checkbox indicator holding it
// matches any of selectors.
func whenParentIn(selectors []string, props ...styles.ApplyProp) styles.ApplyProp {
	children := make([]string, len(selectors))
	for index, selector := range selectors {
		children[index] = selector + " > *"
	}
	return whenIn(children, props...)
}
