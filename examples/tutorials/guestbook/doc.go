// Package guestbook is the finished code of the guestbook tutorial: a
// form that htmx sends to the server, which checks it and answers with
// the form again, with its errors or empty, and the new list of entries.
// Without script, the same form posts to the page and works the same way.
package guestbook

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/htmx -tidy=false
