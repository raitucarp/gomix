// Package todo is the finished code of the todo list tutorial: tasks
// added, ticked off and deleted through htmx, each change answered by the
// server with only the part of the page it touches.
package todo

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/htmx,icons,icons/lucide -tidy=false
