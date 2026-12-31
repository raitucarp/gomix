// Package toast renders brief messages that appear in a corner of the
// page and leave on their own: Open UI's toast.
//
// A page renders one Toaster, a region that assistive technology watches
// for new messages. Toasts get into it three ways: rendered by the server
// inside the Toaster (such as after a form post); created on click by a
// Trigger, whose toast is built in Go; or created by client code, with a
// gomix-toast event or the gomixToasts Alpine store. Toasts pause while
// the pointer or focus is on them.
//
//	Toaster(Toast("Signed in").TypeSuccess())
//	ToastTrigger(Button(Text("Save")), Toast("Saved").Description("All changes are stored."))
package toast

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/button,components/close_button,components/spinner,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
