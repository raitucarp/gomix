package treeview

// treeViewData is the tree view's behaviour, defined in
// scripts/gomixTreeView.js.
const treeViewData RegisteredData = "gomixTreeView"

// The bind objects gomixTreeView defines for the parts.
const (
	treeBinding            RegisteredBinding = "tree"
	itemBinding            RegisteredBinding = "item"
	rowBinding             RegisteredBinding = "row"
	branchIndicatorBinding RegisteredBinding = "branchIndicator"
	checkboxBinding        RegisteredBinding = "checkbox"
	groupBinding           RegisteredBinding = "group"
	hiddenInputsBinding    RegisteredBinding = "hiddenInputs"
)

// engineOptions is the options object gomixTreeView takes.
type engineOptions struct {
	Multiple   bool     `json:"multiple,omitempty"`
	Checkboxes bool     `json:"checkboxes,omitempty"`
	Value      []string `json:"value,omitempty"`
	Expanded   []string `json:"expanded,omitempty"`
	Checked    []string `json:"checked,omitempty"`
}
