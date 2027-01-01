package gomix

// CloseCode says why a web socket closed, as RFC 6455 numbers the reasons.
// Codes from 4000 to 4999 are an app's own, such as CloseCode(4001) for a
// room that is full.
type CloseCode int

// The reasons a web socket closes.
const (
	// CloseNormal: the socket did what it was for.
	CloseNormal CloseCode = 1000
	// CloseGoingAway: the server is stopping, or the page is going away.
	CloseGoingAway CloseCode = 1001
	// CloseProtocolError: a side broke the web socket protocol.
	CloseProtocolError CloseCode = 1002
	// CloseUnsupportedData: a message of a kind the socket does not take.
	CloseUnsupportedData CloseCode = 1003
	// ClosePolicyViolation: a message that breaks the socket's rules.
	ClosePolicyViolation CloseCode = 1008
	// CloseMessageTooBig: a message larger than the socket reads.
	CloseMessageTooBig CloseCode = 1009
	// CloseInternalError: the server failed.
	CloseInternalError CloseCode = 1011
	// CloseServiceRestart: the server is restarting; the browser may
	// open the socket again after a while, as htmx's ws extension does.
	CloseServiceRestart CloseCode = 1012
	// CloseTryAgainLater: the server is busy, or the client reads too
	// slowly to keep up.
	CloseTryAgainLater CloseCode = 1013
)
