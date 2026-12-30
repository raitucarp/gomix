package htmx

// QueuePolicy is which events a trigger keeps while a request is in
// flight.
type QueuePolicy string

const (
	// QueueFirst keeps the first event.
	QueueFirst QueuePolicy = "first"
	// QueueLast keeps the last event; htmx's default.
	QueueLast QueuePolicy = "last"
	// QueueAll keeps every event, to send one request after another.
	QueueAll QueuePolicy = "all"
	// QueueNone drops events that come during a request.
	QueueNone QueuePolicy = "none"
)
