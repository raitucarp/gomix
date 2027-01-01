package gomix

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// standardServer is the Server built on Go's http.ServeMux.
type standardServer struct {
	mux *http.ServeMux
	// methods are the methods routed at each pattern, for the Allow header
	// of a request with another.
	methods map[string][]string
}

// StandardServer is the server apps use unless ServeWith names another,
// built on the patterns of Go's http.ServeMux. A request with a method the
// pattern does not take is answered with StatusMethodNotAllowed and the
// methods it does; one no pattern matches goes to the pages.
//
// Its patterns hold variables as {name}, and a last variable that takes
// the rest of the path as {name:.+}; other patterns in variables, such as
// {id:[0-9]+}, are for servers that match them.
func StandardServer() Server {
	return &standardServer{mux: http.NewServeMux(), methods: map[string][]string{}}
}

func (server *standardServer) Handle(method Method, pattern LocationPath, handler http.Handler) {
	path := standardPattern(pattern)
	server.mux.Handle(string(method)+" "+path, handler)
	if _, routed := server.methods[path]; !routed {
		server.mux.Handle(path, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			server.refuseMethod(path, writer)
		}))
	}
	server.methods[path] = append(server.methods[path], string(method))
	if method == MethodGet {
		server.methods[path] = append(server.methods[path], string(MethodHead))
	}
}

func (server *standardServer) Otherwise(handler http.Handler) {
	server.mux.Handle("/", handler)
}

func (server *standardServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writer, request)
}

// refuseMethod answers a request whose method the pattern at path does
// not take.
func (server *standardServer) refuseMethod(path string, writer http.ResponseWriter) {
	methods := slices.Clone(server.methods[path])
	slices.Sort(methods)
	writer.Header().Set(string(HeaderAllow), strings.Join(methods, ", "))
	NewProblem(StatusMethodNotAllowed, "This address takes "+strings.Join(methods, ", ")+".").write(writer)
}

// standardPattern writes a gomix route path as an http.ServeMux pattern.
// A path that ends in a slash matches itself alone, not every path under
// it; a last variable {name:.+} or {name:.*} takes the rest of the path.
func standardPattern(pattern LocationPath) string {
	path := string(pattern)
	variables, err := pathVariables(path)
	if err != nil {
		panic(fmt.Sprintf("gomix: route %s: %v", pattern, err))
	}
	var written strings.Builder
	last := 0
	for index, variable := range variables {
		written.WriteString(path[last:variable.start])
		_, expression, patterned := strings.Cut(path[variable.start+1:variable.end-1], ":")
		switch {
		case !patterned:
			written.WriteString("{" + variable.name + "}")
		case (expression == ".+" || expression == ".*") && index == len(variables)-1 && variable.end == len(path):
			written.WriteString("{" + variable.name + "...}")
		default:
			panic(fmt.Sprintf("gomix: route %s: the standard server cannot match {%s:%s}; leave the pattern out, or serve with a server that matches it", pattern, variable.name, expression))
		}
		last = variable.end
	}
	written.WriteString(path[last:])
	result := written.String()
	if strings.HasSuffix(result, "/") {
		result += "{$}"
	}
	return result
}
