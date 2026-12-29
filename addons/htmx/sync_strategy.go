package htmx

// SyncStrategy is what happens when this element's request overlaps one
// of the element it is synchronized with: the part of hx-sync after the
// colon.
type SyncStrategy string

const (
	// SyncDrop drops this request while the other is in flight; htmx's
	// default.
	SyncDrop SyncStrategy = "drop"
	// SyncAbort drops this request while the other is in flight, and
	// aborts this one when the other is sent.
	SyncAbort SyncStrategy = "abort"
	// SyncReplace aborts the request in flight and sends this one.
	SyncReplace SyncStrategy = "replace"
	// SyncQueueFirst queues the first request made during one in flight.
	SyncQueueFirst SyncStrategy = "queue first"
	// SyncQueueLast queues the last request made during one in flight.
	SyncQueueLast SyncStrategy = "queue last"
	// SyncQueueAll queues every request made during one in flight.
	SyncQueueAll SyncStrategy = "queue all"
)
