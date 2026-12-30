package hyperscript

// CustomEvent is an event of your own, sent with Send and answered with
// On. Its name is generated, so sender and handler share the Go value
// rather than a name typed twice.
type CustomEvent struct {
	name string
}

// NewEvent declares an event of your own.
func NewEvent() CustomEvent { return CustomEvent{name: GeneratedName("Event")} }

// Name is how hyperscript names the event.
func (event CustomEvent) Name() string { return event.name }

// HyperscriptHandler writes the event alone as a handler.
func (event CustomEvent) HyperscriptHandler() string { return event.name }
