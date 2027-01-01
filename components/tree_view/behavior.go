package treeview

import "github.com/raitucarp/gomix/components/internal/behavior"

// treeViewData is the tree view's behaviour, defined in
// scripts/gomixTreeView.js.
const treeViewData behavior.ScriptData = "gomixTreeView"

// The bind objects gomixTreeView defines for the parts.
const (
	treeBinding            behavior.ScriptBinding = "tree"
	itemBinding            behavior.ScriptBinding = "item"
	rowBinding             behavior.ScriptBinding = "row"
	branchIndicatorBinding behavior.ScriptBinding = "branchIndicator"
	checkboxBinding        behavior.ScriptBinding = "checkbox"
	groupBinding           behavior.ScriptBinding = "group"
	hiddenInputsBinding    behavior.ScriptBinding = "hiddenInputs"
)

// engineOptions is the options object gomixTreeView takes.
type engineOptions struct {
	Multiple   bool     `json:"multiple,omitempty"`
	Checkboxes bool     `json:"checkboxes,omitempty"`
	Value      []string `json:"value,omitempty"`
	Expanded   []string `json:"expanded,omitempty"`
	Checked    []string `json:"checked,omitempty"`
}
