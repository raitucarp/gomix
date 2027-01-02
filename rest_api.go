package gomix

import (
	"net/http"

	"github.com/raitucarp/gomix/openapi"
)

// restAPI is what RestAPI declares: the operations of the app's API, and
// what is said of it.
type restAPI struct {
	operations []operation
	// formats are the formats the API reads and writes bodies in; see
	// BodyFormats.
	formats []BodyFormat
	// info names the API in its document; see APITitle.
	info openapi.Info
}

// RestAPI declares the app's API, a peer of Web: each operation a method at
// a route, answered by a typed handler. The API and the pages are served
// together, on the server ServeWith names.
//
//	App(
//		Web(...),
//		RestAPI(
//			Get(BooksRoute, listBooks),
//			Post(BooksRoute, addBook),
//			Get(BookRoute, showBook),
//			Delete(BookRoute, removeBook),
//		),
//	)
//
// A static build leaves the API out: it answers requests as they come.
func RestAPI(operations ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.declareGroup(operations, RestScope)
		}
	}
}

// AppHandler builds the app that params declare and answers its requests,
// pages and API alike, without starting a server: for tests, with
// net/http/httptest, and for serving the app inside another program.
func AppHandler(params ...AppParam) http.Handler {
	return newApplication(params...).handler()
}

// handler is the app's server with every route in place: the API's
// operations, the sockets and streams at their path in every language the
// site speaks, the pages, fragments and files, and the not-found page for
// every other request.
func (app *Application) handler() http.Handler {
	server := app.server
	if server == nil {
		server = StandardServer()
	}
	for _, operation := range app.rest.operations {
		server.Handle(operation.method, operation.path, operation.handler)
		if operation.skipsCSRFCheck {
			app.skipCSRFCheck(operation.path)
		}
	}
	for _, route := range app.routes {
		server.Handle(route.method, route.path, route.handler)
	}
	languages := app.siteLanguages()
	for _, live := range app.liveRoutes {
		for _, language := range languages {
			server.Handle(MethodGet, LocationPath(languagePath(language, languages, string(live.path))), live.handler)
		}
	}
	app.routeWeb(server)
	if app.static != "" {
		// A static build writes files: sessions, forgery tokens and
		// per-request nonces have no request to belong to.
		return server
	}
	return app.wrapLayers(server)
}
