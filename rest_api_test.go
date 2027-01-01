package gomix

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

type shelfBook struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type newShelfBook struct {
	Title string   `json:"title" form:"title"`
	Tags  []string `json:"tags" form:"tag"`
}

func (book newShelfBook) Validate() error {
	if strings.TrimSpace(book.Title) == "" {
		return Unprocessable("A book needs a title.").Field("title", "is empty")
	}
	return nil
}

type shelfAddress struct {
	Limit int `query:"limit"`
}

type shelfBookAddress struct {
	ID int `route:"id"`
}

var (
	shelfRoute     = NewRoute[shelfAddress]("/api/books")
	shelfBookRoute = NewRoute[shelfBookAddress]("/api/books/{id}")
	shelfFormRoute = NewRoute[shelfAddress]("/api/forms/books")
	brokenRoute    = NewRoute[shelfAddress]("/api/broken")
)

// shelfAPI is a small API over one book, beside a page at /.
func shelfAPI() http.Handler {
	books := map[int]shelfBook{1: {ID: 1, Title: "Dune"}}
	return AppHandler(
		Web(PageAt("/", PageTitle("Home"))),
		RestAPI(
			Get(shelfRoute, func(request Request[shelfAddress, Nothing]) (*Response[[]shelfBook], error) {
				list := []shelfBook{books[1]}
				if request.Address.Limit == 0 {
					list = list[:0]
				}
				return JSON(list), nil
			}),
			Post(shelfRoute, func(request Request[shelfAddress, newShelfBook]) (*Response[shelfBook], error) {
				book := shelfBook{ID: 2, Title: request.Body.Title}
				return Created(book).Location(shelfBookRoute.Href(shelfBookAddress{ID: book.ID})), nil
			}),
			Post(shelfFormRoute, func(request Request[shelfAddress, newShelfBook]) (*Response[Nothing], error) {
				return SeeOther("/books/" + request.Body.Title + "/" + strings.Join(request.Body.Tags, "+")), nil
			}),
			Get(shelfBookRoute, func(request Request[shelfBookAddress, Nothing]) (*Response[shelfBook], error) {
				book, found := books[request.Address.ID]
				if !found {
					return nil, NotFound("No book has that number.")
				}
				return JSON(book).Header(HeaderCacheControl, "no-cache"), nil
			}),
			Delete(shelfBookRoute, func(request Request[shelfBookAddress, Nothing]) (*Response[Nothing], error) {
				return NoContent(), nil
			}),
			Get(brokenRoute, func(request Request[shelfAddress, Nothing]) (*Response[string], error) {
				return nil, errors.New("the database is down")
			}),
		),
	)
}

func call(t *testing.T, handler http.Handler, method Method, path string, mediaType MediaType, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(string(method), path, strings.NewReader(body))
	if mediaType != "" {
		request.Header.Set(string(HeaderContentType), string(mediaType))
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func problemIn(t *testing.T, recorder *httptest.ResponseRecorder) Problem {
	t.Helper()
	if got := recorder.Header().Get(string(HeaderContentType)); got != string(MediaTypeProblemJSON) {
		t.Fatalf("a problem was sent as %q:\n%s", got, recorder.Body)
	}
	var problem Problem
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("the problem is not JSON: %v\n%s", err, recorder.Body)
	}
	return problem
}

func TestAnswersWithTheHandlersJSON(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodGet, "/api/books/1", "", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d:\n%s", recorder.Code, recorder.Body)
	}
	if got := recorder.Header().Get(string(HeaderContentType)); got != string(MediaTypeJSON) {
		t.Errorf("sent as %q", got)
	}
	if got := recorder.Header().Get(string(HeaderCacheControl)); got != "no-cache" {
		t.Errorf("the handler's header is %q", got)
	}
	if got := recorder.Body.String(); got != `{"id":1,"title":"Dune"}` {
		t.Errorf("body %s", got)
	}
}

func TestReadsTheQueryIntoTheAddress(t *testing.T) {
	if got := call(t, shelfAPI(), MethodGet, "/api/books?limit=5", "", "").Body.String(); got != `[{"id":1,"title":"Dune"}]` {
		t.Errorf("with a limit: %s", got)
	}
	if got := call(t, shelfAPI(), MethodGet, "/api/books", "", "").Body.String(); got != `[]` {
		t.Errorf("without a limit: %s", got)
	}
}

func TestReportsAProblemTheHandlerReturns(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodGet, "/api/books/9", "", "")
	problem := problemIn(t, recorder)
	if recorder.Code != http.StatusNotFound || problem.Status != StatusNotFound || problem.Title != "Not Found" || problem.Detail != "No book has that number." {
		t.Errorf("status %d, problem %+v", recorder.Code, problem)
	}
}

func TestAPathThatNamesNothingIsNotFound(t *testing.T) {
	if recorder := call(t, shelfAPI(), MethodGet, "/api/books/dune", "", ""); recorder.Code != http.StatusNotFound {
		t.Errorf("status %d:\n%s", recorder.Code, recorder.Body)
	}
}

func TestAQueryThatDoesNotFitIsABadRequest(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodGet, "/api/books?limit=many", "", "")
	if problem := problemIn(t, recorder); problem.Status != StatusBadRequest {
		t.Errorf("problem %+v", problem)
	}
}

func TestCreatesFromAJSONBody(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodPost, "/api/books", MediaTypeJSON, `{"title":"Emma"}`)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status %d:\n%s", recorder.Code, recorder.Body)
	}
	if got := recorder.Header().Get(string(HeaderLocation)); got != "/api/books/2" {
		t.Errorf("location %q", got)
	}
	if got := recorder.Body.String(); got != `{"id":2,"title":"Emma"}` {
		t.Errorf("body %s", got)
	}
}

func TestTurnsDownABodyItsValidateRefuses(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodPost, "/api/books", MediaTypeJSON, `{"title":" "}`)
	problem := problemIn(t, recorder)
	if recorder.Code != http.StatusUnprocessableEntity || len(problem.Fields) != 1 || problem.Fields[0] != (FieldProblem{Field: "title", Detail: "is empty"}) {
		t.Errorf("status %d, problem %+v", recorder.Code, problem)
	}
}

func TestTurnsDownBodiesItCannotRead(t *testing.T) {
	cases := []struct {
		name      string
		mediaType MediaType
		body      string
		status    StatusCode
	}{
		{"no body", MediaTypeJSON, "", StatusBadRequest},
		{"broken JSON", MediaTypeJSON, `{"title":`, StatusBadRequest},
		{"an unknown kind", MediaTypeXML, `<book/>`, StatusUnsupportedMediaType},
		{"too large", MediaTypeJSON, `{"title":"` + strings.Repeat("a", bodyLimit) + `"}`, StatusContentTooLarge},
	}
	for _, test := range cases {
		recorder := call(t, shelfAPI(), MethodPost, "/api/books", test.mediaType, test.body)
		if problem := problemIn(t, recorder); problem.Status != test.status || StatusCode(recorder.Code) != test.status {
			t.Errorf("%s: status %d, problem %+v", test.name, recorder.Code, problem)
		}
	}
}

func TestReadsAFormAndSendsTheClientOn(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodPost, "/api/forms/books", MediaTypeForm, "title=Emma&tag=novel&tag=classic")
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status %d:\n%s", recorder.Code, recorder.Body)
	}
	if got := recorder.Header().Get(string(HeaderLocation)); got != "/books/Emma/novel+classic" {
		t.Errorf("location %q", got)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("a redirect has a body: %s", recorder.Body)
	}
}

func TestNoContentSendsNoBody(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodDelete, "/api/books/1", "", "")
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 || recorder.Header().Get(string(HeaderContentType)) != "" {
		t.Errorf("status %d, type %q, body %q", recorder.Code, recorder.Header().Get(string(HeaderContentType)), recorder.Body)
	}
}

func TestRefusesAMethodTheAddressDoesNotTake(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodPut, "/api/books/1", MediaTypeJSON, `{}`)
	if problem := problemIn(t, recorder); problem.Status != StatusMethodNotAllowed {
		t.Errorf("problem %+v", problem)
	}
	if got := recorder.Header().Get(string(HeaderAllow)); got != "DELETE, GET, HEAD" {
		t.Errorf("allow %q", got)
	}
}

func TestHidesAnErrorThatIsNoProblem(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodGet, "/api/broken", "", "")
	problem := problemIn(t, recorder)
	if problem.Status != StatusInternalServerError || strings.Contains(recorder.Body.String(), "database") {
		t.Errorf("problem %+v\n%s", problem, recorder.Body)
	}
}

func TestServesThePagesBesideTheAPI(t *testing.T) {
	recorder := call(t, shelfAPI(), MethodGet, "/", "", "")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "<title>Home") {
		t.Errorf("status %d:\n%s", recorder.Code, recorder.Body)
	}
	if recorder := call(t, shelfAPI(), MethodGet, "/nowhere", "", ""); recorder.Code != http.StatusNotFound || strings.Contains(recorder.Header().Get(string(HeaderContentType)), "json") {
		t.Errorf("an unknown page: status %d, type %q", recorder.Code, recorder.Header().Get(string(HeaderContentType)))
	}
}

func TestStandardPatterns(t *testing.T) {
	cases := map[LocationPath]string{
		"/books/{id}":         "/books/{id}",
		"/books/":             "/books/{$}",
		"/files/{path:.+}":    "/files/{path...}",
		"/shelves/{shelf}/x/": "/shelves/{shelf}/x/{$}",
		"/books/{id:[0-9]+}":  "/books/{id}",
	}
	for pattern, want := range cases {
		if got, _ := standardPattern(pattern); got != want {
			t.Errorf("%s: %s, want %s", pattern, got, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a variable that takes the rest of the path was taken before the end")
		}
	}()
	standardPattern("/files/{path:.+}/raw")
}

// countingServer is a Server that notes what it routes, in place of the
// standard one.
type countingServer struct {
	Server
	routed []string
}

func (server *countingServer) Handle(method Method, pattern LocationPath, handler http.Handler) {
	server.routed = append(server.routed, string(method)+" "+string(pattern))
	server.Server.Handle(method, pattern, handler)
}

func TestServesWithTheServerItIsGiven(t *testing.T) {
	server := &countingServer{Server: StandardServer()}
	handler := AppHandler(ServeWith(server), RestAPI(Delete(shelfBookRoute, func(request Request[shelfBookAddress, Nothing]) (*Response[Nothing], error) {
		return NoContent(), nil
	})))
	if !slices.Contains(server.routed, "DELETE /api/books/{id}") || !slices.Contains(server.routed, "GET /favicon.ico") {
		t.Errorf("the server routed %v", server.routed)
	}
	if recorder := call(t, handler, MethodDelete, "/api/books/1", "", ""); recorder.Code != http.StatusNoContent {
		t.Errorf("status %d", recorder.Code)
	}
}
