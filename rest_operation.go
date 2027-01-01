package gomix

import (
	"errors"
	"net/http"
)

// operation is a method at an address of the API, and what answers it.
type operation struct {
	method  Method
	path    LocationPath
	handler http.Handler
}

// Get answers GET requests at route with handle, which reads what is at the
// address. It answers HEAD requests too, without the body. Address, Body and
// Answer come from handle's own types:
//
//	func showBook(request Request[BookAddress, Nothing]) (*Response[Book], error) {
//		book, found := shelf.Find(request.Address.ID)
//		if !found {
//			return nil, NotFound("No book has that number.")
//		}
//		return JSON(book), nil
//	}
//
//	RestAPI(Get(BookRoute, showBook))
func Get[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return restOperation(MethodGet, route, handle)
}

// Post answers POST requests at route with handle, which adds to what is at
// the address, such as a new item of a list.
func Post[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return restOperation(MethodPost, route, handle)
}

// Put answers PUT requests at route with handle, which replaces what is at
// the address with the body.
func Put[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return restOperation(MethodPut, route, handle)
}

// Patch answers PATCH requests at route with handle, which changes part of
// what is at the address.
func Patch[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return restOperation(MethodPatch, route, handle)
}

// Delete answers DELETE requests at route with handle, which removes what is
// at the address.
func Delete[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return restOperation(MethodDelete, route, handle)
}

// restOperation adds the operation to the app's API.
func restOperation[Address, Body, Answer any](method Method, route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(params ...any) {
			app.rest.operations = append(app.rest.operations, operation{
				method:  method,
				path:    route.Path(),
				handler: operationHandler(&app.rest, route, handle),
			})
		}
	}
}

// operationHandler reads a request's address and body, asks handle, and
// sends its answer, or the problem that stopped it.
func operationHandler[Address, Body, Answer any](api *restAPI, route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		address, err := route.Address(heldRequest{request})
		if err != nil {
			if failure, found := errors.AsType[*addressValueError](err); found && failure.inPath {
				NotFound("Nothing is at this address.").Because(err).write(writer)
				return
			}
			BadRequest(err.Error()).Because(err).write(writer)
			return
		}
		body, problem := readBody[Body](writer, request, api.bodyFormats())
		if problem != nil {
			problem.write(writer)
			return
		}
		response, err := handle(Request[Address, Body]{Address: address, Body: body, request: request})
		if err != nil {
			problemOf(err).write(writer)
			return
		}
		if response == nil {
			NoContent().write(writer, request, nil)
			return
		}
		response.write(writer, request, api.bodyFormats())
	})
}
