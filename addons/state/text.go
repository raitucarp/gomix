package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// TextValue is text kept on the page.
type TextValue struct {
	place
	initial string
}

// Text keeps text on the page, starting as initial.
func Text(initial string) *TextValue {
	return &TextValue{place: newPlace(), initial: initial}
}

// AcrossPage keeps the text in the page-wide store.
func (text *TextValue) AcrossPage() *TextValue {
	text.acrossPage()
	return text
}

// Set gives the text a new value.
func (text *TextValue) Set(to string) hyperscript.Command {
	return text.set(hyperscript.Words(to))
}

// Reset gives the text its starting value again.
func (text *TextValue) Reset() hyperscript.Command { return text.Set(text.initial) }

func (text *TextValue) start() hyperscript.Command {
	return text.starting(hyperscript.Words(text.initial))
}

func (text *TextValue) display() string { return text.initial }
