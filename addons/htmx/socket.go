package htmx

// ConnectSocket opens a web socket to address, such as a socket route's
// Href, and swaps each element of the HTML the server sends into the
// element with its id, as hx-swap-oob does: ws-connect. It turns on
// ExtensionWebSocket, whose script ExtensionAddon loads. The extension
// opens the socket again when it closes with CloseTryAgainLater,
// CloseServiceRestart or CloseInternalError, or drops.
func (builder *htmx) ConnectSocket(address string) *htmx {
	builder.addExtensions(ExtensionWebSocket)
	return builder.attribute("ws-connect", address)
}

// SendToSocket sends the element's form, or its own value, over the
// socket an element around it connected, when it is triggered: ws-send.
// The message is JSON: each field by its name, with SocketRequest's
// headers.
func (builder *htmx) SendToSocket() *htmx {
	builder.element.AddAttributeBool("ws-send")
	return builder
}
