package tabs

// Variant is the look of tabs.
type Variant string

const (
	// Line underlines the selected tab on a line under the list.
	Line Variant = "line"
	// Subtle tints the selected tab.
	Subtle Variant = "subtle"
	// Enclosed sets the tabs in a tray, the selected one raised.
	Enclosed Variant = "enclosed"
	// Outline joins the selected tab to its panel, like a folder tab.
	Outline Variant = "outline"
	// Plain only colours the selected tab's text.
	Plain Variant = "plain"
)
