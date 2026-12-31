package gomix

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

type postAddress struct {
	Slug   string    `route:"slug"`
	Page   int       `query:"page"`
	Tags   []string  `query:"tag"`
	Drafts bool      `query:"drafts"`
	Since  time.Time `query:"since"`
}

var postRoute = NewRoute[postAddress]("/posts/{slug}")

// An address becomes a path with its variables filled and a query string
// of the fields that hold more than their zero value.
func TestRouteHref(t *testing.T) {
	for _, test := range []struct {
		address postAddress
		want    string
	}{
		{postAddress{Slug: "hello"}, "/posts/hello"},
		{postAddress{Slug: "a b/c"}, "/posts/a%20b/c"},
		{postAddress{Slug: "hello", Page: 2}, "/posts/hello?page=2"},
		{postAddress{Slug: "hello", Tags: []string{"go", "web"}, Drafts: true}, "/posts/hello?drafts=true&tag=go&tag=web"},
		{postAddress{Slug: "hello", Since: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)}, "/posts/hello?since=2026-12-31T00%3A00%3A00Z"},
	} {
		if got := postRoute.Href(test.address); got != test.want {
			t.Errorf("Href(%+v) = %q, want %q", test.address, got, test.want)
		}
	}
}

// A variable with a pattern of its own, braces and all, is filled whole.
func TestRouteHrefWithPatternVariables(t *testing.T) {
	type codeAddress struct {
		Language string `route:"language"`
		File     string `route:"file"`
	}
	route := NewRoute[codeAddress]("/code/{language:[a-z]{2,}}/{file:.+}/")
	if got := route.Href(codeAddress{Language: "go", File: "site/landing.go"}); got != "/code/go/site/landing.go/" {
		t.Errorf("got %q", got)
	}
}

func TestRouteLink(t *testing.T) {
	link := postRoute.Link(postAddress{Slug: "hello", Page: 3}, element.Text("Hello")).Render()
	if !strings.Contains(link, `href="/posts/hello?page=3"`) || !strings.Contains(link, ">Hello</a>") {
		t.Errorf("got %s", link)
	}
}

// A page reads its address back from the request it answers.
func TestRouteAddressFromRequest(t *testing.T) {
	app := newApplication(Web(
		PageAt(postRoute.Path(), PageComponent(func(page *Page) components.IsComponent {
			address, err := postRoute.Address(page)
			if err != nil {
				return element.P(element.Text("error: " + err.Error()))
			}
			return element.P(element.Text(fmt.Sprintf("%s|%d|%v|%v|%s", address.Slug, address.Page, address.Tags, address.Drafts, address.Since.Format(time.DateOnly))))
		})),
	))
	router := app.getMuxRouter()
	for address, want := range map[string]string{
		"/posts/hello":                                        "hello|0|[]|false|0001-01-01",
		"/posts/hello?page=2&tag=go&tag=web":                  "hello|2|[go web]|false|0001-01-01",
		"/posts/hello?drafts=true&since=2026-12-31T00:00:00Z": "hello|0|[]|true|2026-12-31",
		"/posts/hello?page=two":                               `error: gomix: route /posts/{slug}: page "two"`,
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, address, nil))
		if body := response.Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: want %q in the page, got %s", address, want, body)
		}
	}
}

// A static build writes a page for each address, at its path alone.
func TestRouteGenerate(t *testing.T) {
	directory := t.TempDir()
	app := newApplication(
		Static(directory),
		Web(PageAt(postRoute.Path(),
			PageComponent(func(page *Page) components.IsComponent {
				address, _ := postRoute.Address(page)
				return element.P(element.Text("post " + address.Slug))
			}),
			postRoute.Generate(postAddress{Slug: "hello"}, postAddress{Slug: "world", Page: 2}),
		)),
	)
	app.generateSSG()
	for _, slug := range []string{"hello", "world"} {
		if page := readFile(t, filepath.Join(directory, "posts", slug, "index.html")); !strings.Contains(page, "post "+slug) {
			t.Errorf("%s: got %s", slug, page)
		}
	}
}

// A route types a fragment too: it is served at the route's pattern, reads
// its address from the request, and a static build writes one file per
// listed address.
func TestRouteGenerateFragments(t *testing.T) {
	directory := t.TempDir()
	app := newApplication(
		Static(directory),
		Web(
			PageAt("/", PageTitle("Home")),
			FragmentAt(postRoute.FragmentPath(),
				FragmentComponent(func(fragment *Fragment) components.IsComponent {
					address, _ := postRoute.Address(fragment)
					return components.Component(element.P(element.Text("preview " + address.Slug)))
				}),
				postRoute.GenerateFragments(postAddress{Slug: "hello"}, postAddress{Slug: "world", Page: 2}),
			),
		),
	)
	app.generateSSG()
	for _, slug := range []string{"hello", "world"} {
		fragment := readFile(t, filepath.Join(directory, "posts", slug, "index.html"))
		if !strings.Contains(fragment, "preview "+slug) || strings.Contains(fragment, "<html") {
			t.Errorf("%s: want the fragment alone, got %s", slug, fragment)
		}
	}
}

// A route whose address does not fit its path fails as it is declared.
func TestNewRouteRefusesAMismatchedAddress(t *testing.T) {
	type missing struct{}
	type extra struct {
		Slug string `route:"slug"`
		Id   string `route:"id"`
	}
	type untagged struct {
		Slug  string `route:"slug"`
		Title string
	}
	type unsupported struct {
		Slug string         `route:"slug"`
		Meta map[string]int `query:"meta"`
	}
	type sliceInPath struct {
		Slug []string `route:"slug"`
	}
	for name, declare := range map[string]func(){
		"no field for a variable":  func() { NewRoute[missing]("/posts/{slug}") },
		"a field with no variable": func() { NewRoute[extra]("/posts/{slug}") },
		"an untagged field":        func() { NewRoute[untagged]("/posts/{slug}") },
		"an unsupported type":      func() { NewRoute[unsupported]("/posts/{slug}") },
		"a slice in the path":      func() { NewRoute[sliceInPath]("/posts/{slug}") },
		"not a struct":             func() { NewRoute[string]("/posts") },
		"an unclosed variable":     func() { NewRoute[missing]("/posts/{slug") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: NewRoute did not panic", name)
				}
			}()
			declare()
		}()
	}
}
