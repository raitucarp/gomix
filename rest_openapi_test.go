package gomix

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/raitucarp/gomix/openapi"
)

type stamped struct {
	Created time.Time `json:"created"`
}

type documentedBook struct {
	stamped
	ID       int       `json:"id"`
	Title    string    `json:"title"`
	Subtitle string    `json:"subtitle,omitempty"`
	Author   *author   `json:"author"`
	Tags     []string  `json:"tags"`
	Rating   *float64  `json:"rating,omitzero"`
	Secret   string    `json:"-"`
	hidden   string    // unexported, so left out
	Related  []*author `json:"related,omitempty"`
}

type author struct {
	Name string `json:"name"`
}

type documentedFilter struct {
	Limit int      `query:"limit"`
	Tags  []string `query:"tag"`
}

var (
	documentedShelf  = NewRoute[documentedFilter]("/api/books")
	documentedBookAt = NewRoute[shelfBookAddress]("/api/books/{id}")
	documentedFile   = NewRoute[fileAddress]("/api/files/{path:.+}")
)

type fileAddress struct {
	Path string `route:"path"`
}

func showDocumentedBook(request Request[shelfBookAddress, Nothing]) (*Response[documentedBook], error) {
	return OK(documentedBook{}), nil
}

func addDocumentedBook(request Request[documentedFilter, newShelfBook]) (*Response[documentedBook], error) {
	return Created(documentedBook{}), nil
}

// nothingAt answers with nothing, for operations whose answer does not
// matter.
func nothingAt(request Request[shelfBookAddress, Nothing]) (*Response[Nothing], error) {
	return NoContent(), nil
}

func documentedApp() *Application {
	return newApplication(
		Name("Bookshop"),
		RestAPI(
			APIVersion("2.1.0"),
			APIDescription("Books and who wrote them."),
			BodyFormats(JSONFormat(), XMLFormat()),
			OpenAPIAt("/api/openapi.json"),
			Get(documentedBookAt, showDocumentedBook, OperationSummary("Show a book"), OperationProblems(StatusGone)),
			Post(documentedShelf, addDocumentedBook, OperationAnswers(StatusCreated), OperationDescription("Adds a book to the shelf."), OperationDeprecated()),
			Delete(documentedBookAt, nothingAt, OperationID("removeBook")),
			Get(documentedFile, func(request Request[fileAddress, Nothing]) (*Response[string], error) {
				return PlainText(""), nil
			}),
		),
	)
}

func TestDescribesTheAPI(t *testing.T) {
	document := documentedApp().OpenAPIDocument()
	if document.OpenAPI != "3.1.0" || document.Info != (openapi.Info{Title: "Bookshop", Version: "2.1.0", Description: "Books and who wrote them."}) {
		t.Errorf("document %s, info %+v", document.OpenAPI, document.Info)
	}
	var paths []string
	for path := range document.Paths {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	if want := []string{"/api/books", "/api/books/{id}", "/api/files/{path}"}; !slices.Equal(paths, want) {
		t.Errorf("paths %v", paths)
	}
}

func TestDescribesAnOperationFromItsHandler(t *testing.T) {
	show := documentedApp().OpenAPIDocument().Paths["/api/books/{id}"].Get
	if show.OperationID != "showDocumentedBook" || show.Summary != "Show a book" {
		t.Errorf("operation %+v", show)
	}
	if len(show.Parameters) != 1 || show.Parameters[0].Name != "id" || show.Parameters[0].In != openapi.InPath || !show.Parameters[0].Required || show.Parameters[0].Schema.Types[0] != openapi.TypeInteger {
		t.Errorf("parameters %+v", show.Parameters)
	}
	answer := show.Responses["200"]
	if answer == nil || answer.Content["application/json"].Schema.ReferenceName() != "documentedBook" || answer.Content["application/xml"] == nil {
		t.Fatalf("answer %+v", answer)
	}
	for _, status := range []string{"404", "406", "410", "default"} {
		response := show.Responses[status]
		if response == nil || response.Content["application/problem+json"].Schema.ReferenceName() != "Problem" {
			t.Errorf("no problem response %s", status)
		}
	}
	if show.RequestBody != nil || show.Responses["422"] != nil {
		t.Errorf("a GET without a body lists a body or its problems")
	}
}

func TestDescribesABodyAndItsProblems(t *testing.T) {
	add := documentedApp().OpenAPIDocument().Paths["/api/books"].Post
	if add.Description != "Adds a book to the shelf." || !add.Deprecated || add.Responses["201"] == nil || add.Responses["200"] != nil {
		t.Errorf("operation %+v", add)
	}
	if add.RequestBody == nil || !add.RequestBody.Required {
		t.Fatal("no body")
	}
	for _, mediaType := range []string{"application/json", "application/xml", "application/x-www-form-urlencoded"} {
		if add.RequestBody.Content[mediaType] == nil {
			t.Errorf("the body is not described as %s", mediaType)
		}
	}
	form := add.RequestBody.Content["application/x-www-form-urlencoded"].Schema
	if form.Properties["title"] == nil || form.Properties["tag"].Types[0] != openapi.TypeArray {
		t.Errorf("form %+v", form.Properties)
	}
	for _, status := range []string{"400", "413", "415", "422"} {
		if add.Responses[status] == nil {
			t.Errorf("no %s", status)
		}
	}
	limit := add.Parameters[0]
	if limit.Name != "limit" || limit.In != openapi.InQuery || limit.Required {
		t.Errorf("query %+v", limit)
	}
}

func TestNamesOperationsWithoutANamedHandler(t *testing.T) {
	document := documentedApp().OpenAPIDocument()
	if got := document.Paths["/api/books/{id}"].Delete.OperationID; got != "removeBook" {
		t.Errorf("named %q", got)
	}
	if got := document.Paths["/api/files/{path}"].Get.OperationID; got != "getApiFilesPath" {
		t.Errorf("a function literal's operation is %q", got)
	}
	if got := document.Paths["/api/books/{id}"].Delete.Responses["204"]; got == nil || got.Content != nil {
		t.Errorf("an answer of Nothing: %+v", got)
	}
}

func TestDescribesTypesAsJSONWritesThem(t *testing.T) {
	document := documentedApp().OpenAPIDocument()
	book := document.Components.Schemas["documentedBook"]
	if book == nil {
		t.Fatal("no documentedBook schema")
	}
	if want := []string{"created", "id", "title", "author", "tags"}; !slices.Equal(book.Required, want) {
		t.Errorf("required %v, want %v", book.Required, want)
	}
	if want := []string{"created", "id", "title", "subtitle", "author", "tags", "rating", "related"}; !slices.Equal(book.PropertyOrder, want) {
		t.Errorf("properties %v, want %v", book.PropertyOrder, want)
	}
	if created := book.Properties["created"]; created.Format != "date-time" {
		t.Errorf("created %+v", created)
	}
	if writer := book.Properties["author"]; len(writer.AnyOf) != 2 || writer.AnyOf[0].ReferenceName() != "author" {
		t.Errorf("a pointer to a struct: %+v", writer)
	}
	if rating := book.Properties["rating"]; !slices.Equal(rating.Types, []openapi.SchemaType{openapi.TypeNumber, openapi.TypeNull}) {
		t.Errorf("a pointer to a number: %+v", rating.Types)
	}
	if document.Components.Schemas["author"] == nil || document.Components.Schemas["Problem"] == nil {
		t.Error("a schema referred to is missing")
	}
}

func TestServesTheDocument(t *testing.T) {
	handler := documentedApp().handler()
	recorder := callWith(t, handler, MethodGet, "/api/openapi.json", nil)
	if recorder.Code != http.StatusOK || recorder.Header().Get(string(HeaderContentType)) != string(MediaTypeJSON) {
		t.Fatalf("status %d, type %q", recorder.Code, recorder.Header().Get(string(HeaderContentType)))
	}
	var document openapi.Document
	if err := json.Unmarshal(recorder.Body.Bytes(), &document); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	id := document.Paths["/api/books/{id}"].Get.Parameters[0].Schema
	if !slices.Equal(id.Types, []openapi.SchemaType{openapi.TypeInteger}) {
		t.Errorf("a type read back: %+v", id.Types)
	}
	var raw map[string]any
	json.Unmarshal(recorder.Body.Bytes(), &raw)
	rating := raw["components"].(map[string]any)["schemas"].(map[string]any)["documentedBook"].(map[string]any)["properties"].(map[string]any)["rating"].(map[string]any)["type"]
	if list, isList := rating.([]any); !isList || len(list) != 2 {
		t.Errorf("a nullable type is written as %v", rating)
	}
}
