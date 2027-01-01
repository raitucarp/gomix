// Package action_bar renders a bar of actions that rises from the bottom
// of the page while items are selected, such as Delete or Share for the
// checked rows of a list.
//
// The bar is a manual popover in the top layer. With Selection it follows
// the checkboxes of one name: it shows while any is checked, counts them
// in its selection count, and its close trigger or Escape unchecks them.
//
//	ActionBar("file-actions",
//		ActionBarSelection(ActionBarSelectionCount(), Text(" selected")),
//		ActionBarSeparator(),
//		Button(Text("Delete")),
//		ActionBarCloseTrigger(),
//	).Selection("files")
package action_bar

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
