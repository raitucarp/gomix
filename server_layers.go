package gomix

import (
	"net/http"
	"slices"
)

// layerOrder places a layer that wraps every request among the others,
// the lowest outermost, so the layers run in the same order however an
// app declares them: the log sees every request, compression wraps what
// the rest write, and the forgery check can read the session.
type layerOrder int

const (
	layerTelemetry layerOrder = iota * 10
	layerLogging
	layerCompression
	layerSecurityPolicy
	layerSessions
	layerForgeryProtection
	layerJobs
	layerUploadProgress
	layerOwnMiddleware
)

// serverLayer is middleware that wraps every request the app serves, and
// its place among the others.
type serverLayer struct {
	order      layerOrder
	middleware Middleware
}

// addLayer wraps every request the app serves with middleware, at order.
func (app *Application) addLayer(order layerOrder, middleware Middleware) {
	app.layers = append(app.layers, serverLayer{order: order, middleware: middleware})
}

// wrapLayers passes handler through the app's layers: the lowest order
// outermost, and layers of one order in the order they were added.
func (app *Application) wrapLayers(handler http.Handler) http.Handler {
	layers := slices.Clone(app.layers)
	slices.SortStableFunc(layers, func(first, second serverLayer) int {
		return int(first.order) - int(second.order)
	})
	for index := len(layers) - 1; index >= 0; index-- {
		handler = layers[index].middleware(handler)
	}
	return handler
}

// ServerMiddleware passes every request the app serves through middleware,
// the first given outermost: pages, fragments, files, the API, sockets and
// streams alike. It runs inside the layers gomix adds itself, such as
// sessions and the forgery check, so it can read the session.
//
//	App(ServerMiddleware(requestIdentifier), Web(...))
func ServerMiddleware(middleware ...Middleware) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			for _, each := range middleware {
				app.addLayer(layerOwnMiddleware, each)
			}
		}
	}
}
