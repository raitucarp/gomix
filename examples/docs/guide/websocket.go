package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   18,
		Slug:    "websockets",
		Title:   "WebSockets",
		Summary: "A connection held open with the browser: typed messages both ways, HTML that htmx swaps in, functions that hyperscript calls, topics that pass a message to everyone in a room, and safe limits from the start.",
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
		Paragraph("Topics live in the app's memory, so they reach the sockets of one server, until ShareTopics shares them."),

		Subheading("HTML for htmx"),
		Paragraph("A socket whose messages are components sends each as its markup, and htmx's hx-ws extension swaps it into the element that opened the socket, or its target, with its swap. ConnectSocket opens the socket from an element of the page, and SendToSocket sends a form over it. HtmxExtensionAddon loads the extension after htmx."),
		CodeListing(webSocketHtmxPageSnippet),
		Paragraph("The handler reads the form into a struct that embeds HtmxSocketRequest, and sends components. An element marked SwapOutOfBand replaces the one with its id instead, and one marked SwapOutOfBandInto goes where its selector says: here each message goes to the end of the list, on every page open in the room."),
		CodeListing(webSocketHtmxHandlerSnippet),
		Bullets(
			"A component brings its styles, as a fragment does. The first time a socket sends a stylesheet, it goes ahead of the markup, into the page's head, so the same message sent again brings no more.",
			"A topic renders each component once in each language, however many sockets send it, so a component must not change once it is published.",
			"htmx sends every field as text, with the headers it sends a request with in Headers. A number needs a string field, or the json option string.",
			"The extension opens the socket again after CloseTryAgainLater, CloseServiceRestart or CloseInternalError, or when the connection drops.",
			"A page in another language opens the socket at its address under the language's tag, /id/ws/rooms/42, as its links go, and the socket renders the components it sends in that language. Language says which it is.",
		),

		Subheading("Functions for hyperscript"),
		Paragraph("HyperScriptRemoteFunctions serves Go functions to hyperscript's socket: the page calls a function by its name with RemoteCall, and the call returns what the function returns, as JSON. The name is a HyperScriptMethodName declared once, so the page and the server cannot disagree on it."),
		CodeListing(webSocketRemoteSnippet),
		Bullets(
			"Arguments is a struct whose fields take the call's arguments in order. An argument that does not fit its field makes the call throw, and the function does not run.",
			"A HyperScriptRemoteError is thrown in the page with its message, for a catch block to read. Any other error goes to the log, and the page reads only that the server failed.",
			"A socket's calls run one at a time, in the order they come. RemoteRequest has the socket's address, and the headers and cookies of the request that opened it.",
			"RemoteFunctions is a handler like any other, so SocketAt's options and the group's middleware apply to it.",
		),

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

		Subheading("JSON in the page"),
		Paragraph("A socket of JSON messages can feed a page too: the hyperscript addon's socket reads each message, and puts what it holds into the page. Load it with HyperScriptExtensionSocket."),
		CodeListing(webSocketPageSnippet),

		Subheading("Many servers"),
		Paragraph("An app on more than one server needs a message published on one to reach the sockets on all of them. ShareTopics shares topics through a Broker, such as Redis or NATS: each server hands it what is published there, and it passes every message to every server, which sends it to its own sockets and streams."),
		CodeListing(webSocketBrokerSnippet),
		Bullets(
			"Each key of a Topics has a subject of its own, and a server subscribes to it only while it has sockets there, so it hears only the rooms it has someone in.",
			"A message crosses the broker as JSON. A component crosses as its markup, rendered on the server that published it once in each language the site speaks, so every server sends each socket the language of its page; Subscribe's functions on other servers get no component, since markup cannot be read back into one.",
			"A shared topic's Publish waits for the broker to take the message, and its subscribers, here too, hear it when the broker passes it back.",
			"MemoryBroker shares topics within one process, so a test can run two apps as two servers.",
		),

		Subheading("Testing"),
		Paragraph("AppHandler builds the app without starting a server; net/http/httptest serves it on a port of its own, and any WebSocket client talks to it, such as github.com/coder/websocket, which gomix serves its sockets with."),
		CodeListing(webSocketTestSnippet),
	)
}
