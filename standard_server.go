package gomix

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

// standardServer is the Server built on Go's http.ServeMux.
type standardServer struct {
	// methods routes by method and path; it holds no pattern without a
	// method, which ServeMux would refuse beside a pattern with one that
	// matches more paths, such as /about beside GET /{page}.
	methods *http.ServeMux
	// paths routes by path alone, to refuse a request whose path is routed
	// but not for its method.
	paths *http.ServeMux
	// routes are what is routed at each ServeMux path.
	routes map[string]*standardRoute
	// literals are the routes of the literal folder paths, by path, which
	// the ServeMuxes do not hold; see literalFolderPath. A server with no
	// map routes them in the ServeMuxes too.
	literals map[string]*standardRoute
	// otherwise answers the requests no pattern matches.
	otherwise http.Handler
}

// standardRoute is what is routed at one path.
type standardRoute struct {
	// path is the path routed, and pattern the ServeMux pattern of the
	// path.
	path, pattern string
	// named are the handlers of the methods routed by name.
	named map[Method]http.Handler
	// anyMethod answers the methods MethodAny stands for that are not
	// routed by name.
	anyMethod http.Handler
	// routed are the methods that have a pattern, for the Allow header.
	routed []Method
}

// anyMethods are the methods MethodAny routes; HEAD comes with GET.
var anyMethods = []Method{MethodGet, MethodPost, MethodPut, MethodPatch, MethodDelete, MethodOptions}

// StandardServer is the server apps use unless ServeWith names another,
// built on the patterns of Go's http.ServeMux. A request with a method the
// path does not take is answered with StatusMethodNotAllowed and the
// methods it does.
//
// A variable with a pattern of its own, such as {id:[0-9]+}, matches one
// segment that the pattern matches whole; a path whose segment does not
// match is not found. A last variable {name:.+} or {name:.*} takes the
// rest of the path, slashes and all; such a variable cannot stand before
// other parts of the path.
func StandardServer() Server {
	server := newStandardServer()
	server.literals = map[string]*standardRoute{}
	return server
}

// newStandardServer is a standard server that routes every path in its
// ServeMuxes.
func newStandardServer() *standardServer {
	return &standardServer{methods: http.NewServeMux(), paths: http.NewServeMux(), routes: map[string]*standardRoute{}}
}

func (server *standardServer) Handle(method Method, pattern LocationPath, handler http.Handler) {
	path, constraints := standardPattern(pattern)
	handler = server.constrained(constraints, handler)
	literal := server.literals != nil && len(constraints) == 0 && literalFolderPath(string(pattern))
	route := server.routes[path]
	if route == nil {
		route = &standardRoute{path: string(pattern), pattern: path, named: map[Method]http.Handler{}}
		server.routes[path] = route
		if literal {
			server.literals[string(pattern)] = route
		} else {
			server.paths.Handle(path, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				route.refuse(writer)
			}))
		}
	}
	methods := []Method{method}
	if method == MethodAny {
		if route.anyMethod != nil {
			panic(fmt.Sprintf("gomix: %s is routed twice", pattern))
		}
		route.anyMethod = handler
		methods = anyMethods
	} else {
		if route.named[method] != nil {
			panic(fmt.Sprintf("gomix: %s %s is routed twice", method, pattern))
		}
		route.named[method] = handler
	}
	for _, routed := range methods {
		if slices.Contains(route.routed, routed) {
			continue
		}
		route.routed = append(route.routed, routed)
		if literal {
			continue
		}
		server.methods.Handle(string(routed)+" "+path, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			route.handlerOf(routed).ServeHTTP(writer, request)
		}))
	}
}

func (server *standardServer) Otherwise(handler http.Handler) {
	server.otherwise = handler
}

func (server *standardServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if server.serveLiteral(writer, request) {
		return
	}
	if _, pattern := server.methods.Handler(request); pattern != "" {
		server.methods.ServeHTTP(writer, request)
		return
	}
	if _, pattern := server.paths.Handler(request); pattern != "" {
		server.paths.ServeHTTP(writer, request)
		return
	}
	server.notFound(writer, request)
}

// notFound answers a request nothing routed takes.
func (server *standardServer) notFound(writer http.ResponseWriter, request *http.Request) {
	if server.otherwise != nil {
		server.otherwise.ServeHTTP(writer, request)
		return
	}
	http.NotFound(writer, request)
}

// constrained answers with handler when every variable matches its
// pattern, and as if nothing were routed when one does not.
func (server *standardServer) constrained(constraints []variableConstraint, handler http.Handler) http.Handler {
	if len(constraints) == 0 {
		return handler
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		for _, constraint := range constraints {
			if !constraint.expression.MatchString(request.PathValue(constraint.name)) {
				server.notFound(writer, request)
				return
			}
		}
		handler.ServeHTTP(writer, request)
	})
}

// handlerOf is what answers method: its own handler, or the one for any.
func (route *standardRoute) handlerOf(method Method) http.Handler {
	if handler := route.named[method]; handler != nil {
		return handler
	}
	return route.anyMethod
}

// refuse answers a request whose method the route does not take.
func (route *standardRoute) refuse(writer http.ResponseWriter) {
	methods := make([]string, 0, len(route.routed)+1)
	for _, method := range route.routed {
		methods = append(methods, string(method))
		if method == MethodGet {
			methods = append(methods, string(MethodHead))
		}
	}
	slices.Sort(methods)
	writer.Header().Set(string(HeaderAllow), strings.Join(methods, ", "))
	NewProblem(StatusMethodNotAllowed, "This address takes "+strings.Join(methods, ", ")+".").write(writer)
}

// variableConstraint is the pattern a path variable's value must match.
type variableConstraint struct {
	name       string
	expression *regexp.Regexp
}

// standardPattern writes a gomix route path as an http.ServeMux pattern,
// with the patterns its variables must match. A path that ends in a slash
// matches itself alone, not every path under it; a last variable
// {name:.+} or {name:.*} takes the rest of the path.
func standardPattern(pattern LocationPath) (string, []variableConstraint) {
	path := string(pattern)
	variables, err := pathVariables(path)
	if err != nil {
		panic(fmt.Sprintf("gomix: route %s: %v", pattern, err))
	}
	var written strings.Builder
	var constraints []variableConstraint
	last := 0
	for index, variable := range variables {
		written.WriteString(path[last:variable.start])
		_, expression, patterned := strings.Cut(path[variable.start+1:variable.end-1], ":")
		rest := expression == ".+" || expression == ".*"
		switch {
		case !patterned:
			written.WriteString("{" + variable.name + "}")
		case rest && index == len(variables)-1 && variable.end == len(path):
			written.WriteString("{" + variable.name + "...}")
		case rest:
			panic(fmt.Sprintf("gomix: route %s: {%s:%s} takes the rest of the path, so it must end the path", pattern, variable.name, expression))
		default:
			written.WriteString("{" + variable.name + "}")
		}
		if patterned && expression != ".*" {
			compiled, err := regexp.Compile("^(?:" + expression + ")$")
			if err != nil {
				panic(fmt.Sprintf("gomix: route %s: {%s:%s}: %v", pattern, variable.name, expression, err))
			}
			constraints = append(constraints, variableConstraint{name: variable.name, expression: compiled})
		}
		last = variable.end
	}
	written.WriteString(path[last:])
	result := written.String()
	if strings.HasSuffix(result, "/") {
		result += "{$}"
	}
	return result, constraints
}
