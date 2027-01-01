// Package element builds HTML elements in typed Go: one builder per tag,
// with a method for each attribute. An attribute whose values are few
// has a method for each value as well, generated from its constants, so
// Button().TypeSubmit() reads as Button().Type(ButtonTypeSubmit) does.
package element

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
