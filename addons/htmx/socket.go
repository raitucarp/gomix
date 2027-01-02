package htmx

// ConnectSocket opens a web socket to address, such as a socket route's
// Href, and swaps the HTML the server sends into the element, or its
// Target, with its Swap: hx-ws:connect. An element of a message marked
// SwapOutOfBand goes to the element with its id instead. It needs
// ExtensionWebSocket, whose script ExtensionAddon loads, which opens the
// socket again when it closes with CloseTryAgainLater,
// CloseServiceRestart or CloseInternalError, or drops. A page in another
// language opens the socket at the address in its language, as its links
// go, so the components the socket sends are in the page's language.
func (builder *htmx) ConnectSocket(address string) *htmx {
	return builder.attribute(connectSocketAttribute, address)
}

// SendToSocket sends the element's form, or its own value, over the
// socket an element around it connected, when it is triggered:
// hx-ws:send. The message is JSON: each field by its name, with
// SocketRequest's headers.
func (builder *htmx) SendToSocket() *htmx { return builder.flag("hx-ws:send") }
