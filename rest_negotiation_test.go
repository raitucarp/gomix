package gomix

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type catalogBook struct {
	XMLName xml.Name `json:"-" xml:"book"`
	ID      int      `json:"id" xml:"id"`
	Title   string   `json:"title" xml:"title"`
}

func bilingualAPI() http.Handler {
	return AppHandler(RestAPI(
		BodyFormats(JSONFormat(), XMLFormat()),
		Get(shelfBookRoute, func(request Request[shelfBookAddress, Nothing]) (*Response[catalogBook], error) {
			return OK(catalogBook{ID: request.Address.ID, Title: "Dune"}), nil
		}),
		Put(shelfBookRoute, func(request Request[shelfBookAddress, catalogBook]) (*Response[catalogBook], error) {
			return JSON(request.Body), nil
		}),
	))
}

func TestAnswersInTheFormatTheRequestPrefers(t *testing.T) {
	cases := []struct {
		accept, mediaType, body string
	}{
		{"", "application/json", `{"id":1,"title":"Dune"}`},
		{"*/*", "application/json", `{"id":1,"title":"Dune"}`},
		{"application/xml", "application/xml", `<book><id>1</id><title>Dune</title></book>`},
		{"application/*;q=0.2, application/xml;q=0.9", "application/xml", `<book><id>1</id><title>Dune</title></book>`},
		{"application/xml;q=0.5, application/json", "application/json", `{"id":1,"title":"Dune"}`},
		{"application/json;q=0, */*", "application/xml", `<book><id>1</id><title>Dune</title></book>`},
	}
	for _, test := range cases {
		recorder := callWith(t, bilingualAPI(), MethodGet, "/api/books/1", http.Header{string(HeaderAccept): {test.accept}})
		if got := recorder.Header().Get(string(HeaderContentType)); got != test.mediaType || recorder.Body.String() != test.body {
			t.Errorf("accept %q: %s %s", test.accept, got, recorder.Body)
		}
		if got := recorder.Header().Get(string(HeaderVary)); got != string(HeaderAccept) {
			t.Errorf("accept %q: vary %q", test.accept, got)
		}
	}
}

func TestAnswersNotAcceptableWhenItSpeaksNoFormatAsked(t *testing.T) {
	recorder := callWith(t, bilingualAPI(), MethodGet, "/api/books/1", http.Header{string(HeaderAccept): {"text/html"}})
	problem := problemIn(t, recorder)
	if problem.Status != StatusNotAcceptable || !strings.Contains(problem.Detail, "application/xml") {
		t.Errorf("problem %+v", problem)
	}
}

func TestReadsABodyInAnyFormatItSpeaks(t *testing.T) {
	recorder := call(t, bilingualAPI(), MethodPut, "/api/books/1", MediaTypeXML, `<book><id>7</id><title>Emma</title></book>`)
	if recorder.Code != http.StatusOK || recorder.Body.String() != `{"id":7,"title":"Emma"}` {
		t.Errorf("status %d: %s", recorder.Code, recorder.Body)
	}
	if recorder := call(t, bilingualAPI(), MethodPut, "/api/books/1", "application/merge-patch+json", `{"id":8,"title":"Emma"}`); recorder.Code != http.StatusOK {
		t.Errorf("a JSON media type was refused: %d %s", recorder.Code, recorder.Body)
	}
	if recorder := call(t, bilingualAPI(), MethodPut, "/api/books/1", MediaTypeXML, `<book><id>`); recorder.Code != http.StatusBadRequest {
		t.Errorf("broken XML: %d", recorder.Code)
	}
}

func TestJSONAnswersInJSONWhateverIsAsked(t *testing.T) {
	recorder := call(t, bilingualAPI(), MethodPut, "/api/books/1", MediaTypeJSON, `{"id":7,"title":"Emma"}`)
	if got := recorder.Header().Get(string(HeaderContentType)); got != string(MediaTypeJSON) || recorder.Header().Get(string(HeaderVary)) != "" {
		t.Errorf("type %q, vary %q", got, recorder.Header().Get(string(HeaderVary)))
	}
}

func TestAnAPIOfOneFormatDoesNotVary(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodPost, "/api/books", MediaTypeJSON, `{"title":"Emma"}`)
	if got := recorder.Header().Get(string(HeaderVary)); got != "" {
		t.Errorf("vary %q", got)
	}
}

// callWith sends a request without a body, with header, to handler.
func callWith(t *testing.T, handler http.Handler, method Method, path string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(string(method), path, nil)
	for name, values := range header {
		request.Header[name] = values
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
