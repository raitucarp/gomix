// Package dialog renders a window over the page that the user must deal
// with before going back to it: Open UI's dialog, including the alert
// dialog role.
//
// The content is a native dialog element shown modally. Its trigger opens
// it with an invoker command (commandfor and command="show-modal"), so it
// needs no script where browsers support invoker commands, and a small
// shared script elsewhere. The browser traps focus inside, closes it on
// Escape, returns focus to the trigger and, through closedby, closes it
// when the backdrop is clicked.
//
//	Dialog("rename",
//		DialogTrigger(Text("Rename")),
//		DialogBackdrop(),
//		DialogContent(
//			DialogHeader(DialogTitle(Text("Rename file"))),
//			DialogBody(Text("Choose a new name.")),
//			DialogFooter(DialogActionTrigger(Text("Cancel"))),
//			DialogCloseTrigger(),
//		),
//	).SizeSmall().PlacementCenter()
package dialog

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
