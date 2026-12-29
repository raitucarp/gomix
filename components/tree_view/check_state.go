package treeview

// checkState is an item's aria-checked value: "true" when it, or every
// enabled item without children inside it, is checked, "mixed" when only
// some are, and "false" otherwise.
func checkState(item *ItemComponent, checked map[string]bool) string {
	leaves := item.leaves()
	if len(item.children) == 0 {
		return map[bool]string{true: "true", false: "false"}[checked[item.value]]
	}
	count := 0
	for _, leaf := range leaves {
		if checked[leaf.value] {
			count++
		}
	}
	switch {
	case count == 0:
		return "false"
	case count == len(leaves):
		return "true"
	default:
		return "mixed"
	}
}
