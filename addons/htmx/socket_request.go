package htmx

// SocketRequest is what htmx sends with each message of SendToSocket,
// besides the form's fields. Embed it in the message a socket reads:
//
//	type ChatForm struct {
//		htmx.SocketRequest
//		Text string `json:"text"`
//	}
//
// Fields come as text, as a form holds them: a number needs a string
// field, or the option `json:",string"`. A name given to more than one
// field comes as a list.
type SocketRequest struct {
	Headers SocketHeaders `json:"HEADERS"`
}

// SocketHeaders are what htmx tells the server about a message, as it
// tells it in the headers of a request.
type SocketHeaders struct {
	// Request is "true".
	Request string `json:"HX-Request"`
	// Trigger is the id of the element that sent the message.
	Trigger string `json:"HX-Trigger"`
	// TriggerName is the name of the element that sent the message.
	TriggerName string `json:"HX-Trigger-Name"`
	// Target is the id of the element hx-target picks.
	Target string `json:"HX-Target"`
	// CurrentAddress is the address of the page.
	CurrentAddress string `json:"HX-Current-URL"`
}
