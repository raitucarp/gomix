package treeview

// treeViewData is the tree view's behaviour, defined in
// scripts/gomixTreeView.js.
const treeViewData ScriptData = "gomixTreeView"

// The bind objects gomixTreeView defines for the parts.
const (
	treeBinding            ScriptBinding = "tree"
	itemBinding            ScriptBinding = "item"
	rowBinding             ScriptBinding = "row"
	branchIndicatorBinding ScriptBinding = "branchIndicator"
	checkboxBinding        ScriptBinding = "checkbox"
	groupBinding           ScriptBinding = "group"
	hiddenInputsBinding    ScriptBinding = "hiddenInputs"
)

// engineOptions is the options object gomixTreeView takes.
type engineOptions struct {
	Multiple   bool     `json:"multiple,omitempty"`
	Checkboxes bool     `json:"checkboxes,omitempty"`
	Value      []string `json:"value,omitempty"`
	Expanded   []string `json:"expanded,omitempty"`
	Checked    []string `json:"checked,omitempty"`
}
