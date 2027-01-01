package gomix

import (
	"net/http"
	"slices"
)

// Middleware wraps what answers a request, to act before and after it, or
// in its place: checking who asks, logging, setting headers. It has the
// shape net/http middleware has, so any written for net/http fits. To turn
// a request down, it answers with a Problem, which is an http.Handler:
//
//	func staffOnly(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
//			if !staff.Allows(request.Header.Get(string(HeaderAuthorization))) {
//				Forbidden("Only staff may do this.").ServeHTTP(writer, request)
//				return
//			}
//			next.ServeHTTP(writer, request)
//		})
//	}
type Middleware func(next http.Handler) http.Handler

// routeGroup is what a group, or RestAPI or WebSocket as a whole, declares
// for its routes.
type routeGroup struct {
	middleware []Middleware
	tags       []string
}

// OperationGroup gathers operations, or sockets, that share middleware and
// tags, which UseMiddleware and GroupTags inside it name. Groups nest: a
// route passes through its outer groups' middleware first.
//
//	RestAPI(
//		Get(ShelfRoute, listBooks),
//		OperationGroup(
//			UseMiddleware(staffOnly),
//			GroupTags("Staff"),
//			Post(ShelfRoute, addBook),
//			Delete(BookRoute, removeBook),
//		),
//	)
func OperationGroup(params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return GroupScope, func(...any) {
			app.declareGroup(params, app.declaring...)
		}
	}
}

// UseMiddleware passes every route of the group, or of the RestAPI or
// WebSocket it is given to, through middleware, the first given outermost.
// A socket passes through it before it opens, so middleware can turn the
// request down.
func UseMiddleware(middleware ...Middleware) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return GroupScope, func(...any) {
			app.group.middleware = append(app.group.middleware, middleware...)
		}
	}
}

// GroupTags tags every operation of the group, or of the API when given to
// RestAPI. Tags gather operations in the API's document and reference.
func GroupTags(tags ...string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return GroupScope, func(...any) {
			app.group.tags = append(app.group.tags, tags...)
		}
	}
}

// declareGroup declares params as a group of the routes scopes take: the
// operations, sockets and streams they add take the group's tags and pass
// through its middleware, whether those come before or after them.
func (app *Application) declareGroup(params []AppParam, scopes ...Scope) {
	outer, outerScopes := app.group, app.declaring
	app.group, app.declaring = routeGroup{}, scopes
	firstOperation, firstLive := len(app.rest.operations), len(app.liveRoutes)
	for _, param := range params {
		scope, declare := param(app)
		if scope == GroupScope || slices.Contains(scopes, scope) {
			declare()
		}
	}
	group := app.group
	app.group, app.declaring = outer, outerScopes
	for index := firstOperation; index < len(app.rest.operations); index++ {
		operation := &app.rest.operations[index]
		operation.tags = append(append([]string{}, group.tags...), operation.tags...)
		operation.handler = group.wrap(operation.handler)
	}
	for index := firstLive; index < len(app.liveRoutes); index++ {
		app.liveRoutes[index].handler = group.wrap(app.liveRoutes[index].handler)
	}
}

// wrap passes handler through the group's middleware, the first outermost.
func (group routeGroup) wrap(handler http.Handler) http.Handler {
	for middleware := len(group.middleware) - 1; middleware >= 0; middleware-- {
		handler = group.middleware[middleware](handler)
	}
	return handler
}
