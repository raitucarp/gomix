package avatar

// Status is a person's availability, shown as a dot on the avatar's edge.
type Status string

const (
	StatusOnline  Status = "online"
	StatusAway    Status = "away"
	StatusBusy    Status = "busy"
	StatusOffline Status = "offline"
)
