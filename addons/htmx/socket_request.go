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
	Headers SocketHeaders `json:"headers"`
}

// SocketHeaders are what htmx tells the server about a message, as it
// tells it in the headers of a request.
type SocketHeaders struct {
	// Request is "true".
	Request string `json:"HX-Request"`
	// Source is the element that sent the message, as its tag and id,
	// such as "form#chat"; SourceID reads the id.
	Source string `json:"HX-Source"`
	// Target is the element Target picks, as its tag and id; TargetID
	// reads the id.
	Target string `json:"HX-Target"`
	// CurrentAddress is the address of the page.
	CurrentAddress string `json:"HX-Current-URL"`
}

// SourceID is the id of the element that sent the message, or "" when it
// has none.
func (headers SocketHeaders) SourceID() string { return elementID(headers.Source) }

// TargetID is the id of the element Target picks, or "" when it has none.
func (headers SocketHeaders) TargetID() string { return elementID(headers.Target) }
