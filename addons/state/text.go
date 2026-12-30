package state

// TextValue is text a component holds, such as a name typed in a form.
type TextValue struct {
	place
	initial string
}

// Text declares text called name, starting as initial.
func Text(name string, initial string) *TextValue {
	return &TextValue{place: newPlace(name), initial: initial}
}

// AcrossPage puts the text in the page-wide store.
func (text *TextValue) AcrossPage() *TextValue {
	text.pageWide = true
	return text
}

// Set makes the text to.
func (text *TextValue) Set(to string) Change { return text.set(literal(to)) }

// Reset brings the text back to how it started.
func (text *TextValue) Reset() Change { return text.Set(text.initial) }

func (text *TextValue) start() string   { return text.starting(literal(text.initial)) }
func (text *TextValue) display() string { return text.initial }
