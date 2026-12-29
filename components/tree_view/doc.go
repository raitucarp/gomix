//gomix:alias TreeView

// Package treeview renders a tree of nested items that open and close,
// such as folders and files: Chakra UI's TreeView, Open UI's tree and the
// WAI-ARIA tree pattern.
//
// One item at a time is in the tab order; the arrow keys move between the
// visible items, Right and Left open and close branches, Home and End jump
// to the ends, * opens every sibling branch and typing finds an item by
// its label. Items can be selected, one or several, or checked with
// tri-state checkboxes, and forms submit the selected or checked values
// through hidden inputs named after the tree. Levels, set sizes and
// positions are rendered on the server.
//
//	TreeView("files",
//		TreeViewItem("src", "src",
//			TreeViewItem("src/main.go", "main.go"),
//			TreeViewItem("src/routes.go", "routes.go"),
//		),
//		TreeViewItem("go.mod", "go.mod"),
//	).Label("Project files").DefaultExpanded("src").DefaultValue("src/main.go")
package treeview

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
