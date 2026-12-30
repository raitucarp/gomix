package state

// Trigger is what a reaction waits for: an event of the browser, named by
// the hyperscript addon, or one of the page's own, declared with Event.
type Trigger interface {
	// Name is the event's name in the page.
	Name() string
}

// PageEvent is an event of the page's own, fired with Send.
type PageEvent struct {
	name string
}

// Event declares an event of the page's own. Send fires it and On waits
// for it, each given the event rather than its name.
func Event() *PageEvent {
	return &PageEvent{name: generatedName("Event")}
}

// Name is the event's name in the page, for a script that listens for
// it.
func (event *PageEvent) Name() string { return event.name }
