package treeview

// checkedState is how much of an item is checked, written as the
// checkbox's data-state.
type checkedState string

const (
	stateUnchecked     checkedState = "unchecked"
	stateChecked       checkedState = "checked"
	statePartlyChecked checkedState = "indeterminate"
)

// checkState is how much of an item is checked: all of it when it, or
// every enabled item without children inside it, is checked, partly when
// only some are, and not at all otherwise.
func checkState(item *ItemComponent, checked map[string]bool) checkedState {
	if len(item.children) == 0 {
		if checked[item.value] {
			return stateChecked
		}
		return stateUnchecked
	}
	leaves := item.leaves()
	count := 0
	for _, leaf := range leaves {
		if checked[leaf.value] {
			count++
		}
	}
	switch {
	case count == 0:
		return stateUnchecked
	case count == len(leaves):
		return stateChecked
	default:
		return statePartlyChecked
	}
}
