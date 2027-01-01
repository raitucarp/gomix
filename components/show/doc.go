// Package show renders content only when a condition holds, and a
// fallback otherwise.
//
// On the server the condition is a Go value, and only the chosen branch
// is rendered, with no wrapper element:
//
//	Show(user.Admin, adminMenu()).Fallback(Text("Read only"))
//
// Bound to Alpine state, both branches are rendered and the browser
// switches between them as the state changes; the Go condition is the
// state of the first paint, so nothing flashes before Alpine starts:
//
//	Show(false, details()).Fallback(summary()).Bind("expanded")
package show

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
