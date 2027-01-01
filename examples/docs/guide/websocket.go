package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   18,
		Slug:    "websockets",
		Title:   "WebSockets",
		Summary: "A connection held open with the browser: typed messages both ways, topics that pass a message to everyone in a room, and safe limits from the start.",
		Content: webSockets,
	})
}

func webSockets() IsComponent {
	return Content(
		Headline("WebSockets"),
		Lead("WebSocket declares an app's web sockets as RestAPI declares its operations: each is a typed route and a handler, which runs for as long as the browser keeps the socket open, reading the messages it sends and sending it messages of its own, at any time."),

		Subheading("Declaring sockets"),
		Paragraph("A socket's route is a typed route like a page's, so the room in /ws/rooms/42 is a field of a struct, and the page links to the socket with Href. SocketAt takes the route and a handler, and the app serves the sockets beside its pages and API, on the same server."),
		CodeListing(webSocketAppSnippet),

		Subheading("Handlers"),
		Paragraph("A handler takes a Socket and returns an error. Its types say what the socket carries: Socket[RoomAddress, ChatMessage, ChatEvent] is opened at a RoomAddress, reads ChatMessage and sends ChatEvent, all as JSON. SocketAt reads them from the handler, so sending the wrong kind of message does not compile."),
		CodeListing(webSocketHandlerSnippet),
		Bullets(
			"Receive is a Go iterator over the browser's messages, which ends when the browser closes the socket, or with an error when the connection fails. A message that does not fit comes with an error too, and the socket goes on.",
			"Send waits until the message is sent, and may be called from any goroutine.",
			"Context ends when the socket does, so work the handler starts for it stops with it.",
			"A path variable that does not fit its field answers 404 Not Found, and the socket never opens.",
		),

		Subheading("Topics"),
		Paragraph("A Topic passes each message published to it to everyone who joined, such as everyone in a chat room. Topics holds a topic for each key, and lets a key's topic go when its last socket leaves. Joining lasts until the handler returns, and Publish never waits: each socket sends in its own time, and one that falls too far behind is closed with CloseTryAgainLater rather than slowing the rest."),
		CodeListing(webSocketTopicsSnippet),
		Paragraph("Topics live in the app's memory, so they reach the sockets of one server."),

		Subheading("Closing"),
		Paragraph("When the handler returns nil, the socket closes normally. When it returns an error, the socket closes with CloseInternalError, and the error goes to the log, never to the browser. Close closes it with a code and a reason the page can show; codes from 4000 to 4999 are the app's own."),
		CodeListing(webSocketCloseSnippet),

		Subheading("Safe from the start"),
		Paragraph("A browser sends its cookies when any page opens a socket, so a socket that trusted them would let another site act as its visitors. A socket therefore takes pages of its own host only, unless SocketOrigins names others. UseMiddleware and OperationGroup work as they do in RestAPI, on the request that opens the socket, so a middleware that writes a Problem turns it down before it opens."),
		CodeListing(webSocketOptionsSnippet),
		Bullets(
			"A message larger than 32 KiB closes the socket with CloseMessageTooBig; SocketReadLimit changes the limit.",
			"Every 30 seconds the socket pings the browser, and closes when no answer comes, so a connection that died quietly does not linger; SocketPingEvery changes how often.",
			"A middleware that wraps the http.ResponseWriter must give its Unwrap method, as http.ResponseController expects, so the socket can take the connection over.",
			"A static build leaves the sockets out, since they need a server.",
		),

		Subheading("In the page"),
		Paragraph("The hyperscript addon's socket connects a page to a socket, and puts what it sends into the page. Load it with HyperScriptExtensionSocket."),
		CodeListing(webSocketPageSnippet),

		Subheading("Testing"),
		Paragraph("AppHandler builds the app without starting a server; net/http/httptest serves it on a port of its own, and any WebSocket client talks to it, such as github.com/coder/websocket, which gomix serves its sockets with."),
		CodeListing(webSocketTestSnippet),
	)
}
