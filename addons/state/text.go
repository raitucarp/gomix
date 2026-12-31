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

// SavedInBrowser saves the text in the browser under key, so it is
// kept between visits and shared by the site's tabs. The server writes the
// starting text; the page reads the saved one as it starts.
func (text *TextValue) SavedInBrowser(key StorageKey) *TextValue {
	text.saveInBrowser(key)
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
