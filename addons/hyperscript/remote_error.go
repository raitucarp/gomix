package hyperscript

// RemoteError is an error a remote function returns for the page: its
// call throws Message, which a catch block reads. Any other error goes to
// the server's log, and the call throws serverFailed, so no detail of the
// server reaches the page.
type RemoteError struct {
	Message string
}

// Error is the message.
func (err *RemoteError) Error() string { return err.Message }

// The messages a call throws when the server cannot answer it.
const (
	serverFailed      = "The server failed."
	noSuchFunction    = "The server has no function called %s."
	argumentsMismatch = "The arguments of %s do not fit: %v"
)
