package show

// The parts of a show bound to Alpine state. The root holds both
// branches; a scope owns the state, and a toggle switches it.
const (
	partContent     = "content"
	partFallback    = "fallback"
	partScope       = "scope"
	partToggle      = "toggle"
	partToggleInput = "toggle-input"
)

// The root's data-state while the content shows, and while the fallback
// does.
const (
	stateOpen   = "open"
	stateClosed = "closed"
)
