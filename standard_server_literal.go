package gomix

import (
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
)

// The standard server keeps the routes of literal folder paths, paths that
// end in a slash and hold no variable, such as /guides/ or /ja/guides/,
// out of its ServeMux and finds them in a map instead. ServeMux checks a
// pattern it is given against every pattern already routed that ends in a
// slash with as many parts, to refuse two that conflict: a site of
// thousands of pages, each in several languages, spent minutes routing
// them before it answered a request. A literal path conflicts with no
// other path, since it is more specific than any pattern it overlaps, so
// the check finds nothing there.
//
// The server answers as ServeMux would with the paths in it: a literal
// path beats any pattern matching the same request, HEAD takes a route for
// GET unless a pattern for HEAD matches, an unclean path such as
// /guides//x/ is redirected to its clean form, and a path routed with a
// trailing slash is redirected to from the same path without one.

// literalFolderPath tells whether a route path is a literal folder path:
// it starts and ends with a slash, is clean, and holds only letters,
// digits and the marks - . _ ~, which a request names the same way
// escaped or not.
func literalFolderPath(route string) bool {
	if !strings.HasPrefix(route, "/") || !strings.HasSuffix(route, "/") || cleanRequestPath(route) != route {
		return false
	}
	for _, character := range route {
		plain := character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || strings.ContainsRune("-._~/", character)
		if !plain {
			return false
		}
	}
	return true
}

// cleanRequestPath is a request path as ServeMux cleans it: with no
// empty, . or .. parts, starting with a slash and ending with one when it
// did.
func cleanRequestPath(requested string) string {
	if requested == "" {
		return "/"
	}
	if requested[0] != '/' {
		requested = "/" + requested
	}
	cleaned := path.Clean(requested)
	if strings.HasSuffix(requested, "/") && cleaned != "/" {
		cleaned += "/"
	}
	return cleaned
}

// literalRoute is the route at a literal folder path that an escaped
// request path names, or nil. ServeMux compares each part of the path,
// unescaped, with a literal part of a pattern; a part holding an escaped
// slash matches no literal part.
func (server *standardServer) literalRoute(escaped string) *standardRoute {
	if !strings.Contains(escaped, "%") {
		return server.literals[escaped]
	}
	parts := strings.Split(escaped, "/")
	for index, part := range parts {
		unescaped, err := url.PathUnescape(part)
		if err != nil || strings.Contains(unescaped, "/") {
			return nil
		}
		parts[index] = unescaped
	}
	return server.literals[strings.Join(parts, "/")]
}

// serveLiteral answers a request that a literal folder path takes, or is
// redirected to, and tells whether it did.
func (server *standardServer) serveLiteral(writer http.ResponseWriter, request *http.Request) bool {
	if len(server.literals) == 0 || request.RequestURI == "*" {
		return false
	}
	escaped := request.URL.EscapedPath()
	cleaned := escaped
	if request.Method != http.MethodConnect {
		// ServeMux cleans the path of every request but CONNECT.
		cleaned = cleanRequestPath(escaped)
	}
	if route := server.literalRoute(cleaned); route != nil {
		if cleaned != escaped {
			request.Pattern = route.pattern
			redirectTemporarily(writer, request, &url.URL{Path: cleaned, RawQuery: request.URL.RawQuery})
			return true
		}
		server.serveAtLiteral(writer, request, route)
		return true
	}
	if strings.HasSuffix(cleaned, "/") {
		return false
	}
	route := server.literalRoute(cleaned + "/")
	if route == nil {
		return false
	}
	if !server.redirectsToLiteral(request, route) {
		return false
	}
	request.Pattern = route.pattern
	redirectTemporarily(writer, request, &url.URL{Path: cleanRequestPath(request.URL.Path) + "/", RawQuery: request.URL.RawQuery})
	return true
}

// serveAtLiteral answers a request whose path is exactly that of route: with
// route's handler for the method; else with a pattern routed for the
// method, or for GET when the method is HEAD, that matches the path too;
// else by refusing the method, since the literal path is the most specific
// one routed without a method.
func (server *standardServer) serveAtLiteral(writer http.ResponseWriter, request *http.Request, route *standardRoute) {
	method := Method(request.Method)
	if slices.Contains(route.routed, method) {
		request.Pattern = string(method) + " " + route.pattern
		route.handlerOf(method).ServeHTTP(writer, request)
		return
	}
	_, pattern := server.methods.Handler(request)
	if method == MethodHead && slices.Contains(route.routed, MethodGet) && !strings.HasPrefix(pattern, string(MethodHead)+" ") {
		request.Pattern = string(MethodGet) + " " + route.pattern
		route.handlerOf(MethodGet).ServeHTTP(writer, request)
		return
	}
	if pattern != "" {
		server.methods.ServeHTTP(writer, request)
		return
	}
	request.Pattern = route.pattern
	route.refuse(writer)
}

// redirectsToLiteral tells whether ServeMux would send a request for a
// path with no trailing slash to the same path with one, where route is.
// Routed for the method, it does unless a pattern matches the path itself
// whole, and does when the path with a slash is matched whole, by route or
// by a pattern; failing both, a pattern that takes the rest of the path
// answers, and failing that the path routed without a method redirects.
func (server *standardServer) redirectsToLiteral(request *http.Request, route *standardRoute) bool {
	_, pattern := server.methods.Handler(request)
	if matchesItself(pattern) {
		return false
	}
	if server.matchesLiteralWhole(request, route) {
		return true
	}
	if pattern != "" {
		return false
	}
	_, pattern = server.paths.Handler(request)
	return !matchesItself(pattern)
}

// matchesLiteralWhole tells whether the first route ServeMux would find
// for the request's method at route's path matches that path whole: route
// itself, when it takes the method, or the method is HEAD and it takes
// GET with no pattern for HEAD there; or a pattern routed for the method.
func (server *standardServer) matchesLiteralWhole(request *http.Request, route *standardRoute) bool {
	method := Method(request.Method)
	if slices.Contains(route.routed, method) {
		return true
	}
	withSlash := request.Clone(request.Context())
	withSlash.URL = &url.URL{Path: route.path}
	withSlash.RequestURI = route.path
	_, pattern := server.methods.Handler(withSlash)
	if pattern != "" && patternMethod(pattern) == method {
		return exactlyAt(pattern, route.path)
	}
	if method == MethodHead && slices.Contains(route.routed, MethodGet) {
		return true
	}
	return pattern != "" && exactlyAt(pattern, route.path)
}

// matchesItself tells whether a ServeMux pattern that a path with no
// trailing slash was matched to matches the path itself and whole: it is
// neither one ending in {$}, which only a redirect to the path with a
// slash matches, nor one that takes the rest of a path.
func matchesItself(pattern string) bool {
	return pattern != "" && !strings.HasSuffix(pattern, "{$}") && !strings.HasSuffix(pattern, "...}")
}

// exactlyAt tells whether a ServeMux pattern matching a folder path
// matches it whole: it does unless it takes the rest of a path and has
// fewer parts than the path.
func exactlyAt(pattern string, folder string) bool {
	if !strings.HasSuffix(pattern, "...}") {
		return true
	}
	_, patternPath, _ := strings.Cut(pattern, "/")
	return strings.Count("/"+patternPath, "/") == strings.Count(folder, "/")
}

// patternMethod is the method a ServeMux pattern names, or "" for none.
func patternMethod(pattern string) Method {
	method, _, found := strings.Cut(pattern, " ")
	if !found {
		return ""
	}
	return Method(method)
}

// redirectTemporarily sends the browser to address, as ServeMux does when
// it cleans a path or adds its trailing slash.
func redirectTemporarily(writer http.ResponseWriter, request *http.Request, address *url.URL) {
	http.RedirectHandler(address.String(), http.StatusTemporaryRedirect).ServeHTTP(writer, request)
}
