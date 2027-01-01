package hyperscript

import "encoding/json"

// RemoteCall is a call a page makes through NewSocket's RemoteCall, as the
// socket reads it.
type RemoteCall struct {
	// Identifier tells the call's reply apart from the others.
	Identifier string `json:"iid"`
	// Function is the name of the function called.
	Function MethodName `json:"function"`
	// Arguments are the call's arguments, each as JSON.
	Arguments []json.RawMessage `json:"args"`
}

// RemoteReply is what a page's call returns, or the message it throws.
type RemoteReply struct {
	// Identifier is the call's.
	Identifier string `json:"iid"`
	// Return is what the function returned.
	Return any `json:"return"`
	// Throw is the message the call throws, when the function failed.
	Throw string `json:"throw,omitempty"`
}
