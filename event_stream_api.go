package gomix

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ServerSentEvents declares the app's event streams, a peer of Web,
// RestAPI and WebSocket: each a typed handler at a route, sending the
// browser events for as long as it stays. UseMiddleware and
// OperationGroup work in it as they do in RestAPI.
//
//	App(
//		Web(...),
//		ServerSentEvents(
//			EventStreamAt(PricesRoute, prices),
//		),
//	)
//
// A stream goes one way, from the server; a page sends with requests as
// usual. A static build leaves the streams out: they need a server.
func ServerSentEvents(params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.declareGroup(params, SSEScope)
		}
	}
}

// EventStreamAt opens an event stream at route for the browsers that ask,
// and runs handle for each until it returns, then ends the stream. An
// error handle returns goes to the log, never to the browser.
//
// handle's type says what the stream carries: *EventStream[Market, Price]
// is opened at a Market and sends Price, and EventStreamAt reads both
// from it. A handler that only joins topics waits for the stream to end:
//
//	func prices(stream *EventStream[Market, Price]) error {
//		stream.Join(markets.Of(stream.Address.Name))
//		<-stream.Context().Done()
//		return nil
//	}
func EventStreamAt[Address, Message any](route *Route[Address], handle func(*EventStream[Address, Message]) error, options ...EventStreamOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return SSEScope, func(...any) {
			settings := defaultStreamSettings()
			for _, option := range options {
				option(&settings)
			}
			app.liveRoutes = append(app.liveRoutes, liveRoute{
				path:    route.Path(),
				handler: streamHandler(app, route, handle, settings),
			})
		}
	}
}

// streamHandler reads the address, opens the stream and runs handle.
func streamHandler[Address, Message any](app *Application, route *Route[Address], handle func(*EventStream[Address, Message]) error, settings streamSettings) http.Handler {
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
		controller := http.NewResponseController(writer)
		// The server's timeouts are for requests that end; a stream lasts
		// as long as the browser stays.
		controller.SetReadDeadline(time.Time{})
		controller.SetWriteDeadline(time.Time{})
		header := writer.Header()
		header.Set(string(HeaderContentType), string(MediaTypeEventStream))
		header.Set(string(HeaderCacheControl), "no-cache")
		writer.WriteHeader(http.StatusOK)
		if settings.reconnectAfter > 0 {
			fmt.Fprintf(writer, "retry: %d\n\n", settings.reconnectAfter.Milliseconds())
		}
		if err := controller.Flush(); err != nil {
			log.Printf("gomix: event stream %s cannot be flushed: %v", route.Path(), err)
			return
		}
		opened, cancel := context.WithCancel(request.Context())
		stream := &EventStream[Address, Message]{
			Address:    address,
			request:    request,
			writer:     writer,
			controller: controller,
			context:    opened,
			cancel:     cancel,
			outbox:     make(chan streamedMessage[Message], socketOutbox),
			rendering:  app.connectionRendering(request),
			sent:       sentStyles{},
		}
		// A server that stops ends the stream, which the browser opens
		// again, on another server or on this one restarted.
		stop := context.AfterFunc(app.lifecycle.closing, stream.cancel)
		defer stop()
		stream.running.Add(1)
		go stream.sendPublished()
		if settings.heartbeatEvery > 0 {
			stream.running.Add(1)
			go stream.beat(settings.heartbeatEvery)
		}
		err = handle(stream)
		stream.finish()
		if err != nil {
			log.Printf("gomix: event stream %s: %v", route.Path(), err)
		}
	})
}
