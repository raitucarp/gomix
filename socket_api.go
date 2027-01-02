package gomix

import (
	"context"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

// WebSocket declares the app's web sockets, a peer of Web and RestAPI:
// each a typed handler at a route, holding a connection to the browser
// open to send messages both ways. UseMiddleware and OperationGroup work
// in it as they do in RestAPI, on the request that opens a socket.
//
//	App(
//		Web(...),
//		WebSocket(
//			UseMiddleware(signedIn),
//			SocketAt(RoomSocketRoute, chat),
//		),
//	)
//
// A static build leaves the sockets out: they need a server.
func WebSocket(params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.declareGroup(params, SocketScope)
		}
	}
}

// SocketAt opens a web socket at route for the browsers that ask, and runs
// handle for each until it returns, then closes the socket: normally when
// it returns nil, and with CloseInternalError when it returns an error,
// which goes to the log and never to the browser.
//
// handle's type says what the socket carries: *Socket[RoomAddress,
// ChatMessage, ChatEvent] is opened at a RoomAddress, reads ChatMessage
// and sends ChatEvent, and SocketAt reads the three from it.
//
//	func chat(socket *Socket[RoomAddress, ChatMessage, ChatEvent]) error {
//		room := rooms.Of(socket.Address.Room)
//		socket.Join(room)
//		for message, err := range socket.Receive() {
//			if err != nil {
//				return err
//			}
//			room.Publish(ChatEvent{Text: message.Text})
//		}
//		return nil
//	}
func SocketAt[Address, In, Out any](route *Route[Address], handle func(*Socket[Address, In, Out]) error, options ...SocketOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return SocketScope, func(...any) {
			settings := defaultSocketSettings()
			for _, option := range options {
				option(&settings)
			}
			app.liveRoutes = append(app.liveRoutes, liveRoute{
				path:    route.Path(),
				handler: socketHandler(app, route, handle, settings),
			})
		}
	}
}

// socketHandler reads the address, opens the socket and runs handle.
func socketHandler[Address, In, Out any](app *Application, route *Route[Address], handle func(*Socket[Address, In, Out]) error, settings socketSettings) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		address, err := route.Address(heldRequest{request})
		if err != nil {
			addressProblem(err).write(writer)
			return
		}
		leave, entered := app.lifecycle.enter()
		if !entered {
			NewProblem(StatusServiceUnavailable, "The server is stopping.").write(writer)
			return
		}
		defer leave()
		connection, err := websocket.Accept(writer, request, &websocket.AcceptOptions{OriginPatterns: settings.origins})
		if err != nil {
			return // Accept has answered the request.
		}
		connection.SetReadLimit(settings.readLimit)
		opened, cancel := context.WithCancel(request.Context())
		socket := &Socket[Address, In, Out]{
			Address:    address,
			request:    request,
			connection: connection,
			context:    opened,
			cancel:     cancel,
			received:   make(chan receivedMessage[In]),
			readDone:   make(chan struct{}),
			sent:       sentStyles{},
			outbox:     make(chan *publishedMessage[Out], socketOutbox),
			rendering:  app.connectionRendering(request),
		}
		// A server that stops closes the socket as restarting, which
		// htmx answers by connecting again.
		stop := context.AfterFunc(app.lifecycle.closing, func() {
			socket.Close(CloseServiceRestart, "The server is restarting.")
		})
		defer stop()
		go socket.read()
		go socket.write()
		if settings.pingEvery > 0 {
			go socket.ping(settings.pingEvery)
		}
		err = handle(socket)
		socket.leaveAll()
		if err != nil {
			log.Printf("gomix: socket %s: %v", route.Path(), err)
			socket.Close(CloseInternalError, "")
		} else {
			socket.Close(CloseNormal, "")
		}
	})
}
