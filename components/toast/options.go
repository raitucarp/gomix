package toast

import "time"

// defaultDuration is how long a toast stays unless Duration says
// otherwise.
const defaultDuration = 5 * time.Second

// options is everything a toast shows and does. The toaster script takes
// the same object, from a Trigger, a gomix-toast event or the store.
type options struct {
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Type        Type    `json:"type"`
	Duration    int64   `json:"duration"`
	Closable    bool    `json:"closable,omitempty"`
	Action      *action `json:"action,omitempty"`
}

// action is a toast's button: its label and the event it sends.
type action struct {
	Label string `json:"label"`
	Event string `json:"event"`
}
