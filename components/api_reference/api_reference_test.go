package api_reference

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/openapi"
)

type book struct {
	ID     int       `json:"id"`
	Title  string    `json:"title"`
	Rating *float64  `json:"rating,omitempty"`
	Shelf  []*author `json:"authors"`
}

type author struct {
	Name string `json:"name"`
}

type bookAddress struct {
	ID int `route:"id"`
}

var bookRoute = gomix.NewRoute[bookAddress]("/api/books/{id}")

func showBook(request gomix.Request[bookAddress, gomix.Nothing]) (*gomix.Response[book], error) {
	return gomix.OK(book{ID: request.Address.ID}), nil
}

func removeBook(request gomix.Request[bookAddress, gomix.Nothing]) (*gomix.Response[gomix.Nothing], error) {
	return gomix.NoContent(), nil
}

func shop() []gomix.AppParam {
	return []gomix.AppParam{
		gomix.Web(PageAt("/reference", gomix.PageTitle("Reference"))),
		gomix.RestAPI(
			gomix.APITitle("Bookshop"),
			gomix.APIVersion("2.0.0"),
			gomix.APIDescription("Books and who wrote them."),
			gomix.GroupTags("Books"),
			gomix.Get(bookRoute, showBook, gomix.OperationSummary("Show a book")),
			gomix.Delete(bookRoute, removeBook, gomix.OperationDeprecated()),
		),
	}
}

func drawn(t *testing.T) string {
	t.Helper()
	recorder := httptest.NewRecorder()
	gomix.AppHandler(shop()...).ServeHTTP(recorder, httptest.NewRequest("GET", "/reference", nil))
	if recorder.Code != 200 {
		t.Fatalf("status %d", recorder.Code)
	}
	body, _ := io.ReadAll(recorder.Body)
	// The page is minified, which may leave attributes unquoted.
	return strings.ReplaceAll(string(body), `"`, "")
}

func TestPageDrawsTheAppsOwnAPI(t *testing.T) {
	html := drawn(t)
	for _, want := range []string{
		"Bookshop", "Version 2.0.0", "Books and who wrote them.",
		">Books</h2>", "Show a book", "/api/books/{id}", ">GET<", ">DELETE<", "Deprecated",
		"id=operation-showBook", "href=#operation-showBook",
		"Parameters", "required", "Responses", ">200<", ">204<", ">404<", ">default<",
		"id=schema-book", "href=#schema-book", "list of author | null", "href=#schema-author", "number (double) | null<",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the reference lacks %s", want)
		}
	}
}

func TestBadgesColourMethodsAndStatuses(t *testing.T) {
	for method, palette := range map[string]string{"GET": "blue", "POST": "green", "PUT": "orange", "PATCH": "cyan", "DELETE": "red", "TRACE": "gray"} {
		if html := methodBadge(method).Element().Render(); !strings.Contains(html, `data-palette="`+palette+`"`) {
			t.Errorf("%s: %s", method, html)
		}
	}
	for status, palette := range map[string]string{"201": "green", "303": "blue", "422": "orange", "503": "red", "default": "gray"} {
		if html := statusBadge(status).Element().Render(); !strings.Contains(html, `data-palette="`+palette+`"`) {
			t.Errorf("%s: %s", status, html)
		}
	}
}

func TestListsOperationsWithoutATagUnderOperations(t *testing.T) {
	document := &openapi.Document{
		OpenAPI: openapi.Version,
		Info:    openapi.Info{Title: "Plain"},
		Paths: map[string]*openapi.PathItem{
			"/ping": {Get: &openapi.Operation{Responses: map[string]*openapi.Response{"204": {Description: "No Content"}}}},
		},
	}
	html := Root(document).Element().Render()
	for _, want := range []string{">Operations</span></h2>", `id="operation-get-ping"`, "GET /ping"} {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "schema-") {
		t.Errorf("a document without schemas lists schemas")
	}
}
