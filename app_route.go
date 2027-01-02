package gomix

import "net/http"

// appRoute is a route the app adds of its own, beside pages, operations
// and live routes: a health check, or a Module's.
type appRoute struct {
	method  Method
	path    LocationPath
	handler http.Handler
}

// addRoute routes handler for method at path.
func (app *Application) addRoute(method Method, path LocationPath, handler http.Handler) {
	app.routes = append(app.routes, appRoute{method: method, path: path, handler: handler})
}
