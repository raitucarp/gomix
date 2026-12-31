// Package chat is the finished code of the chat tutorial: Northwind's
// support chat, in which the server renders the conversation, htmx sends
// each message and adds it to the log, and the assistant's answer is
// written word by word.
package chat

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/htmx -tidy=false
