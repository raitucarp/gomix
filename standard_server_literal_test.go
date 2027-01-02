package gomix

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// standardRouting is a route a standard server takes.
type standardRouting struct {
	method Method
	path   LocationPath
}

// answeringPattern is a handler that answers with words and the pattern
// the request was matched to.
func answeringPattern(words string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(words + " " + request.Pattern))
	})
}

// routingSets are sets of routes that cover how a literal folder path
// meets the other patterns: beside variables, a rest of a path, other
// methods and its own form without a trailing slash.
var routingSets = [][]standardRouting{
	{
		{MethodAny, "/"}, {MethodAny, "/guides/"}, {MethodAny, "/guides/static/"},
		{MethodAny, "/ja/guides/"}, {MethodAny, "/guides"}, {MethodGet, "/about"},
		{MethodGet, "/{page}/"}, {MethodPost, "/guides/{name}/"}, {MethodPost, "/forms/"}, {MethodDelete, "/forms/"},
		{MethodGet, "/shop/"}, {MethodPut, "/{section}/{item}/"},
	},
	{
		{MethodGet, "/docs/"}, {MethodGet, "/{rest:.+}"}, {MethodPost, "/posts/"},
		{MethodAny, "/a/b/"}, {MethodGet, "/a/{rest:.+}"}, {MethodGet, "/files/{path:.+}"}, {MethodPost, "/files/{path:.+}"},
		{MethodGet, "/files/readme/"},
	},
	{
		{MethodPost, "/only/"}, {MethodHead, "/head/"}, {MethodGet, "/head/"},
		{MethodAny, "/{a}/{b}/{c}/"}, {MethodGet, "/x/y/z/"},
	},
}

// requestedPaths are request paths that reach literal folder paths
// exactly, without their trailing slash, unclean, escaped, or not at all.
var requestedPaths = []string{
	"/", "/guides/", "/guides", "/guides//", "/./guides/", "/x/../guides/", "/gu%69des/",
	"/guides/static/", "/guides/static", "/guides/other/", "/guides/other", "/ja/guides",
	"/ja/guides/", "/about", "/about/", "/files/readme/", "/files/readme", "/files/a/b",
	"/forms/", "/forms", "/shop", "/shop/", "/shop/item/", "/docs/", "/docs", "/posts",
	"/posts/", "/a/b", "/a/b/", "/a/b/c", "/only", "/only/", "/head/", "/head", "/x/y/z",
	"/x/y/z/", "/x/y/w/", "/missing", "/missing/", "/guides/?page=2", "/guides?page=2",
	"/guides//?page=2", "/gu%2Fides/",
}

var requestedMethods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
	http.MethodDelete, http.MethodOptions, http.MethodConnect, "PURGE",
}

// A standard server answers every request as it would with its literal
// folder paths in its ServeMuxes: the same status, body, pattern and
// headers for every method and path.
func TestStandardServerAnswersLiteralPathsAsServeMux(t *testing.T) {
	for set, routings := range routingSets {
		literal, reference := StandardServer(), Server(newStandardServer())
		for _, server := range []Server{literal, reference} {
			for _, routing := range routings {
				server.Handle(routing.method, routing.path, answeringPattern(fmt.Sprint(routing.method, " ", routing.path)))
			}
			server.Otherwise(answeringPattern("missing"))
		}
		for _, method := range requestedMethods {
			for _, path := range requestedPaths {
				got, want := httptest.NewRecorder(), httptest.NewRecorder()
				literal.ServeHTTP(got, httptest.NewRequest(method, path, nil))
				reference.ServeHTTP(want, httptest.NewRequest(method, path, nil))
				if got.Code != want.Code || got.Body.String() != want.Body.String() ||
					got.Header().Get("Location") != want.Header().Get("Location") ||
					got.Header().Get(string(HeaderAllow)) != want.Header().Get(string(HeaderAllow)) {
					t.Errorf("set %d, %s %s: got %d %q %v, want %d %q %v", set, method, path,
						got.Code, got.Body, got.Header(), want.Code, want.Body, want.Header())
				}
			}
		}
	}
}

// Literal folder paths stay out of the ServeMuxes, which would otherwise
// check each against every other.
func TestStandardServerKeepsLiteralPathsOutOfServeMux(t *testing.T) {
	server := StandardServer().(*standardServer)
	server.Handle(MethodAny, "/guides/", answering("guides"))
	server.Handle(MethodGet, "/{page}/", answering("page"))
	if len(server.literals) != 1 || server.literals["/guides/"] == nil {
		t.Errorf("literal routes: %v", server.literals)
	}
	if _, pattern := server.methods.Handler(httptest.NewRequest(http.MethodGet, "/guides/", nil)); pattern != "GET /{page}/{$}" {
		t.Errorf("the ServeMux holds the literal path: %q", pattern)
	}
}
