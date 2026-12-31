// Package messages holds the words gomix components say of their own, such
// as a close button's label or "3 files chosen", in every language gomix
// ships: one JSON file per language in catalog/, and a typed method for
// each message, which components call through Messages. A page says each
// in its own language; a component's script says its templates through
// the gomixSay magic.
package messages

//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages -folder catalog
