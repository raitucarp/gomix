package gomix

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// answering is a handler that answers with words.
func answering(words string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(words))
	})
}

func standardTestServer() Server {
	server := StandardServer()
	server.Handle(MethodGet, "/books/{id:[0-9]+}", answering("book"))
	server.Handle(MethodAny, "/books/{id:[0-9]+}/notes", answering("notes"))
	server.Handle(MethodDelete, "/books/{id:[0-9]+}/notes", answering("notes deleted"))
	server.Handle(MethodGet, "/files/{path:.+}", answering("file"))
	server.Handle(MethodAny, "/files/readme", answering("readme"))
	server.Otherwise(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
		writer.Write([]byte("missing"))
	}))
	return server
}

func TestStandardServerRoutes(t *testing.T) {
	cases := []struct {
		method, path, want string
		status             int
	}{
		{http.MethodGet, "/books/12", "book", http.StatusOK},
		{http.MethodHead, "/books/12", "", http.StatusOK},
		{http.MethodGet, "/books/twelve", "missing", http.StatusNotFound},
		{http.MethodPost, "/books/12/notes", "notes", http.StatusOK},
		{http.MethodDelete, "/books/12/notes", "notes deleted", http.StatusOK},
		{http.MethodGet, "/files/a/b.txt", "file", http.StatusOK},
		{http.MethodGet, "/files/readme", "readme", http.StatusOK},
		{http.MethodPost, "/files/readme", "readme", http.StatusOK},
		{http.MethodGet, "/shelves", "missing", http.StatusNotFound},
	}
	server := standardTestServer()
	for _, test := range cases {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, nil))
		if recorder.Code != test.status || (test.method != http.MethodHead && recorder.Body.String() != test.want) {
			t.Errorf("%s %s: %d %q, want %d %q", test.method, test.path, recorder.Code, recorder.Body, test.status, test.want)
		}
	}
}

func TestStandardServerRefusesAnotherMethod(t *testing.T) {
	recorder := httptest.NewRecorder()
	standardTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/books/12", nil))
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get(string(HeaderAllow)) != "GET, HEAD" {
		t.Errorf("%d, allow %q", recorder.Code, recorder.Header().Get(string(HeaderAllow)))
	}
}

func TestStandardServerRefusesARouteTwice(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a route was taken twice")
		}
	}()
	server := StandardServer()
	server.Handle(MethodGet, "/books", answering("one"))
	server.Handle(MethodGet, "/books", answering("two"))
}
