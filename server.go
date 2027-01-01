package gomix

import "net/http"

// Server carries an app's requests to what answers them. StandardServer,
// built on Go's net/http, is the default; ServeWith puts another in its
// place, such as an adapter for a router an app already uses.
//
// A server routes with Handle and falls back to Otherwise. Patterns are
// gomix route paths, such as /books/{id}; however it matches them, the
// server makes each variable readable with the request's PathValue, which
// Route.Address reads.
type Server interface {
	// Handle routes requests with method at pattern to handler.
	Handle(method Method, pattern LocationPath, handler http.Handler)
	// Otherwise answers the requests no pattern matches: the app's pages.
	Otherwise(handler http.Handler)
	http.Handler
}

// ServeWith serves the app with server in place of StandardServer.
func ServeWith(server Server) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.server = server
		}
	}
}
