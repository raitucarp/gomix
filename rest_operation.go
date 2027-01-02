package gomix

import (
	"errors"
	"net/http"
	"reflect"
	"runtime"
	"strings"
)

// operation is a method at an address of the API, what answers it, and
// what the API's document says of it.
type operation struct {
	method  Method
	path    LocationPath
	handler http.Handler

	// address, body and answer are the types of the handler's request
	// address, request body and answer.
	address, body, answer reflect.Type
	// fields are the address's variables.
	fields addressFields
	// handlerName is the handler's function name, the operation's
	// identifier unless OperationID names another.
	handlerName string

	summary     string
	description string
	tags        []string
	identifier  string
	deprecated  bool
	answers     StatusCode
	problems    []StatusCode
	// skipsCSRFCheck leaves the operation out of CSRFProtection's check.
	skipsCSRFCheck bool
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
func Get[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options ...OperationOption) AppParam {
	return restOperation(MethodGet, route, handle, options)
}

// Post answers POST requests at route with handle, which adds to what is at
// the address, such as a new item of a list.
func Post[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options ...OperationOption) AppParam {
	return restOperation(MethodPost, route, handle, options)
}

// Put answers PUT requests at route with handle, which replaces what is at
// the address with the body.
func Put[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options ...OperationOption) AppParam {
	return restOperation(MethodPut, route, handle, options)
}

// Patch answers PATCH requests at route with handle, which changes part of
// what is at the address.
func Patch[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options ...OperationOption) AppParam {
	return restOperation(MethodPatch, route, handle, options)
}

// Delete answers DELETE requests at route with handle, which removes what is
// at the address.
func Delete[Address, Body, Answer any](route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options ...OperationOption) AppParam {
	return restOperation(MethodDelete, route, handle, options)
}

// restOperation adds the operation to the app's API.
func restOperation[Address, Body, Answer any](method Method, route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error), options []OperationOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(params ...any) {
			declared := operation{
				method:      method,
				path:        route.Path(),
				handler:     operationHandler(&app.rest, route, handle),
				address:     reflect.TypeFor[Address](),
				body:        reflect.TypeFor[Body](),
				answer:      reflect.TypeFor[Answer](),
				fields:      route.fields,
				handlerName: functionName(handle),
			}
			for _, option := range options {
				option(&declared)
			}
			app.rest.operations = append(app.rest.operations, declared)
		}
	}
}

// functionName is the name of a named function, without its package, or
// "" for a function literal.
func functionName(function any) string {
	name := runtime.FuncForPC(reflect.ValueOf(function).Pointer()).Name()
	name = name[strings.LastIndex(name, ".")+1:]
	if strings.HasPrefix(name, "func") || strings.Contains(name, "-") {
		return ""
	}
	return name
}

// operationHandler reads a request's address and body, asks handle, and
// sends its answer, or the problem that stopped it.
func operationHandler[Address, Body, Answer any](api *restAPI, route *Route[Address], handle func(Request[Address, Body]) (*Response[Answer], error)) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		address, err := route.Address(heldRequest{request})
		if err != nil {
			addressProblem(err).write(writer)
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

// addressProblem is the problem with an address that does not fit its
// route: not found when a path variable does not fit, a bad request when a
// query parameter does not.
func addressProblem(err error) *Problem {
	if failure, found := errors.AsType[*addressValueError](err); found && failure.inPath {
		return NotFound("Nothing is at this address.").Because(err)
	}
	return BadRequest(err.Error()).Because(err)
}
