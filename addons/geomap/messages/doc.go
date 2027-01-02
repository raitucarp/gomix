// Package messages holds the words the map addon says of its own, such as
// the name of a map's region, in every language gomix ships: one JSON
// file per language in catalog/, and a typed method for each message.
package messages

//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages -folder catalog
