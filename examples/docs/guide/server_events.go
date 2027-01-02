package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   19,
		Slug:    "server-sent-events",
		Title:   "Server-sent events",
		Summary: "A stream of events from the server, for prices, progress and feeds: typed, fed by the same topics as web sockets, and swapped into the page by htmx.",
		Content: serverSentEvents,
	})
}

func serverSentEvents() IsComponent {
	return Content(
		Headline("Server-sent events"),
		Lead("An event stream goes one way: the server sends the page events for as long as it stays, and the page sends what it has to say with ordinary requests. It is plain HTTP, so it passes proxies that turn web sockets away, and the browser opens it again by itself when the connection drops."),

		Subheading("Declaring streams"),
		Paragraph("ServerSentEvents declares the app's streams beside Web, RestAPI and WebSocket, and EventStreamAt takes a typed route and a handler. An event's name is a ServerEvent, declared once: the stream sends it, and htmx and hyperscript listen for it by the same constant."),
		CodeListing(serverEventsAppSnippet),

		Subheading("Handlers"),
		Paragraph("A handler takes an EventStream, whose types say what it is opened at and what it sends: EventStream[MarketAddress, Price] sends Price, as JSON. Send sends a ServerMessage, the event a page hears when it names none; SendEvent names the event. Join and JoinAs send every message of a topic, the same topics web sockets join. A handler that only joins topics waits for the stream to end, which its Context says."),
		CodeListing(serverEventsHandlerSnippet),
		Bullets(
			"A stream whose messages are components sends each as its markup, with its styles ahead the first time, as a web socket does, and in the language of the page that opened it: a page in Indonesian opens /id/events/markets/GO.",
			"A stream that falls too far behind a topic is ended rather than slowing the rest, and the browser opens it again.",
			"When the handler returns, the stream ends, and the browser opens it again after a while. An error goes to the log, never to the browser.",
			"A path variable that does not fit its field answers 404 Not Found.",
		),

		Subheading("Resuming"),
		Paragraph("When the connection drops, the browser opens the stream again by itself, and what was sent meanwhile is lost unless the events carry ids. SendWithID and SendEventWithID send an event with a ServerEventID, such as a message's number in a chat's history. The browser keeps the last id it read and sends it when it opens the stream again; LastEventID reads it, so the handler sends what came after and the page misses nothing."),
		CodeListing(serverEventsResumeSnippet),
		Bullets(
			"An event sent without an id leaves the browser's last id as it is.",
			"Line breaks and NUL characters are left out of an id, as the stream cannot carry them.",
		),

		Subheading("HTML for htmx"),
		Paragraph("htmx's hx-sse extension opens the stream from an element with ConnectEventStream, and swaps its unnamed messages, those Send sends, into that element. An element inside swaps in the data of the named events SwapOnServerEvent lists, with its own target and swap, or sends its own request each time an event comes, with TriggerWith and HtmxServerEventOf. Given an event, ConnectEventStream closes the stream for good when the server sends it."),
		CodeListing(serverEventsHtmxSnippet),

		Subheading("JSON for hyperscript"),
		Paragraph("hyperscript's event source reads a stream of JSON, and runs commands for each event by name. Load it with HyperScriptExtensionEventSource."),
		CodeListing(serverEventsHyperscriptSnippet),

		Subheading("Keeping streams open"),
		Paragraph("A stream lasts longer than the server's timeouts allow a request, so it lifts them for itself. Every 30 seconds it writes a comment the browser ignores, which finds a connection that died quietly and keeps proxies from closing a quiet one. UseMiddleware and OperationGroup guard streams as they do operations and sockets."),
		CodeListing(serverEventsOptionsSnippet),
		Bullets(
			"EventStreamHeartbeatEvery changes how often the comment is written; zero never writes it.",
			"EventStreamReconnectAfter tells the browser how long to wait before it opens the stream again.",
			"A middleware that wraps the http.ResponseWriter must give its Unwrap method, so the stream can flush each event and lift the timeouts.",
			"A static build leaves the streams out, since they need a server.",
		),

		Subheading("Many servers"),
		Paragraph("Topics live in one server's memory. ShareTopics shares them through a Broker, so a price published on any server reaches the streams open on every server."),
		ExternalLink("Sharing topics between servers", "/guides/websockets#many-servers"),
	)
}
