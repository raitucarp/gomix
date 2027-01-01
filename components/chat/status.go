package chat

// Status is how far a message of the reader's has got.
type Status string

const (
	// StatusSending is a message on its way to the server.
	StatusSending Status = "sending"
	// StatusSent is a message the server has.
	StatusSent Status = "sent"
	// StatusDelivered is a message on the other person's device.
	StatusDelivered Status = "delivered"
	// StatusRead is a message the other person has seen.
	StatusRead Status = "read"
	// StatusFailed is a message that could not be sent.
	StatusFailed Status = "failed"
)
