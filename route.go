package gomix

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/raitucarp/gomix/element"
)

// Route is a page address with variables, typed by Address: a struct
// whose fields are the address's variables. A field tagged route:"slug"
// fills {slug} in the path; a field tagged query:"page" is the page query
// parameter. Links, static paths and the values read back from a request
// all go through Address, so a misspelled or missing variable fails to
// compile instead of making a broken link.
//
//	type PostAddress struct {
//		Slug string `route:"slug"`
//		Page int    `query:"page"`
//	}
//
//	var PostRoute = NewRoute[PostAddress]("/posts/{slug}")
//
//	PageAt(PostRoute.Path(), PageComponent(postPage), PostRoute.Generate(addresses...))
//	PostRoute.Link(PostAddress{Slug: "hello"}, Text("Hello"))  // <a href="/posts/hello">
//	address, err := PostRoute.Address(page)                    // read back from the request
type Route[Address any] struct {
	path      LocationPath
	variables []pathVariable
	fields    addressFields
}

// NewRoute declares the route at path, a pattern such as
// "/posts/{slug}". Every variable of the path needs a field of Address
// tagged route with its name, and every such field a variable; fields
// tagged query are the query string. NewRoute panics when the two do not
// match, or when a field has a type an address cannot hold, so a route
// declared at package level fails as the program starts.
func NewRoute[Address any](path LocationPath) *Route[Address] {
	variables, err := pathVariables(string(path))
	if err != nil {
		panic(fmt.Sprintf("gomix: route %s: %v", path, err))
	}
	fields, err := fieldsOf[Address]()
	if err != nil {
		panic(fmt.Sprintf("gomix: route %s: %v", path, err))
	}
	if err := fields.match(variables); err != nil {
		panic(fmt.Sprintf("gomix: route %s: %v", path, err))
	}
	return &Route[Address]{path: path, variables: variables, fields: fields}
}

// Path is the route's pattern, for PageAt.
func (route *Route[Address]) Path() LocationPath {
	return route.path
}

// Href is the address of a page of the route: its path, with each
// variable filled from address, and its query string, which leaves out
// the query fields that hold their zero value.
func (route *Route[Address]) Href(address Address) string {
	href := route.pathOf(address)
	if query := route.fields.query(address).Encode(); query != "" {
		href += "?" + query
	}
	return href
}

// Link is a link to the page of the route at address.
func (route *Route[Address]) Link(address Address, children ...element.IsElement) *element.HtmlElement {
	return element.A(children...).Href(route.Href(address)).Element()
}

// Generate lists the pages of the route a static build writes, one for
// each address. A static file has no query string, so only the path of
// each address counts.
func (route *Route[Address]) Generate(addresses ...Address) AppParam {
	paths := make([]string, len(addresses))
	for index, address := range addresses {
		paths[index] = route.pathOf(address)
	}
	return StaticGenerationPath(paths...)
}

// requested is what a route reads an address from: a page or a fragment,
// each with the request it answers.
type requested interface {
	Request() *http.Request
}

// Address reads the address of the page being rendered from its request:
// the path's variables and the query string. A query parameter that is
// missing leaves its field at its zero value; a value that does not fit
// its field, such as page=two for an int, is an error.
func (route *Route[Address]) Address(from requested) (Address, error) {
	var address Address
	request := from.Request()
	if err := route.fields.read(&address, request.PathValue, request.URL.Query()); err != nil {
		return address, fmt.Errorf("gomix: route %s: %w", route.path, err)
	}
	return address, nil
}

// pathOf fills the route's pattern with the path fields of address. Each
// value is escaped segment by segment, so a value with slashes, for a
// variable such as {file:.+}, keeps them.
func (route *Route[Address]) pathOf(address Address) string {
	values := route.fields.path(address)
	var path strings.Builder
	last := 0
	for _, variable := range route.variables {
		path.WriteString(string(route.path[last:variable.start]))
		segments := strings.Split(values[variable.name], "/")
		for index, segment := range segments {
			segments[index] = url.PathEscape(segment)
		}
		path.WriteString(strings.Join(segments, "/"))
		last = variable.end
	}
	path.WriteString(string(route.path[last:]))
	return path.String()
}
