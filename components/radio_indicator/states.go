package radio_indicator

import (
	"github.com/raitucarp/gomix/styles"
	"strings"
)

// The selectors of the radio indicator's states: its own data-state or
// data-disabled, or the state of a native radio button right before it.
var (
	checkedSelectors  = []string{`[data-state="checked"]`, `:checked + *`}
	disabledSelectors = []string{`[data-disabled]`, `:disabled + *`}
	// focusSelectors match while a native input right before has keyboard
	// focus, so the drawn mark shows the focus ring the input cannot.
	focusSelectors = []string{`:focus-visible + *`}
)

// whenIn applies props to the radio indicator while it matches any of
// selectors.
func whenIn(selectors []string, props ...styles.ApplyProp) styles.ApplyProp {
	return styles.Is(append([]styles.ApplyProp{styles.SelectorParam(strings.Join(selectors, ", "))}, props...)...)
}

// whenChecked applies props to the radio indicator while it is checked.
func whenChecked(props ...styles.ApplyProp) styles.ApplyProp {
	return whenIn(checkedSelectors, props...)
}

// whenParentChecked applies props to a part while the radio indicator holding
// it is checked.
func whenParentChecked(props ...styles.ApplyProp) styles.ApplyProp {
	children := make([]string, len(checkedSelectors))
	for index, selector := range checkedSelectors {
		children[index] = selector + " > *"
	}
	return whenIn(children, props...)
}
