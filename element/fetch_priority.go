package element

// FetchPriority is the priority of a fetch relative to the page's other
// fetches.
type FetchPriority string

const (
	FetchPriorityHigh FetchPriority = "high"
	FetchPriorityLow  FetchPriority = "low"
	FetchPriorityAuto FetchPriority = "auto"
)
