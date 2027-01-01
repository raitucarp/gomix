package gomix

import "net/http"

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

// restGroup is what a group, or the API as a whole, declares for its
// operations.
type restGroup struct {
	middleware []Middleware
	tags       []string
}

// OperationGroup gathers operations that share middleware and tags, which
// UseMiddleware and GroupTags inside it name. Groups nest: an operation
// passes through its outer groups' middleware first.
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
		return RestScope, func(...any) {
			app.rest.declareGroup(app, params)
		}
	}
}

// UseMiddleware passes every operation of the group, or of the API when
// given to RestAPI, through middleware, the first given outermost.
func UseMiddleware(middleware ...Middleware) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) {
			app.rest.group.middleware = append(app.rest.group.middleware, middleware...)
		}
	}
}

// GroupTags tags every operation of the group, or of the API when given to
// RestAPI. Tags gather operations in the API's document and reference.
func GroupTags(tags ...string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) {
			app.rest.group.tags = append(app.rest.group.tags, tags...)
		}
	}
}

// declareGroup declares params as a group: the operations they add take
// the group's tags and pass through its middleware, whether those come
// before or after them.
func (api *restAPI) declareGroup(app *Application, params []AppParam) {
	outer := api.group
	api.group = restGroup{}
	first := len(api.operations)
	for _, param := range params {
		scope, declare := param(app)
		if scope == RestScope {
			declare()
		}
	}
	group := api.group
	api.group = outer
	for index := first; index < len(api.operations); index++ {
		operation := &api.operations[index]
		operation.tags = append(append([]string{}, group.tags...), operation.tags...)
		for middleware := len(group.middleware) - 1; middleware >= 0; middleware-- {
			operation.handler = group.middleware[middleware](operation.handler)
		}
	}
}
