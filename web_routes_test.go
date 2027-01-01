package gomix

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// saying is a page component that says words and the request's method.
func saying(words string) func(page *Page) components.IsComponent {
	return func(page *Page) components.IsComponent {
		return element.Text(words + " " + page.Request().Method)
	}
}

func routedShop() http.Handler {
	return AppHandler(
		Web(
			Assets(fstest.MapFS{
				"about":            {Data: []byte("asset about")},
				"public/logo.svg":  {Data: []byte("<svg></svg>")},
				"tasks/7/raw.txt":  {Data: []byte("raw")},
				"rye/index.html":   {Data: []byte("asset rye")},
				"favicon.ico":      {Data: []byte("icon")},
				"images/{odd}.png": {Data: []byte("odd")},
			}),
			PageAt("/", PageComponent(saying("home"))),
			PageAt("/about", PageComponent(saying("about"))),
			PageAt("/rye/", PageComponent(saying("rye"))),
			PageAt("/both", PageComponent(saying("both"))),
			PageAt("/both/", PageComponent(saying("both slash"))),
			PageAt("/tasks/{number:[0-9]+}", PageComponent(saying("task"))),
			PageAt("/books/{id}", PageComponent(saying("book page"))),
		),
		RestAPI(Get(shelfBookRoute, func(request Request[shelfBookAddress, Nothing]) (*Response[string], error) {
			return PlainText("book operation"), nil
		})),
	)
}

func send(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestPagesAnswerEveryMethod(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		if body := send(t, routedShop(), method, "/about").Body.String(); !strings.Contains(body, "about "+method) {
			t.Errorf("%s /about: %s", method, body)
		}
	}
}

func TestAPageAnswersAtTheOtherSlashFormByRedirecting(t *testing.T) {
	cases := []struct {
		method, path, location string
		status                 int
	}{
		{http.MethodGet, "/about/", "/about", http.StatusMovedPermanently},
		{http.MethodGet, "/about/?page=2", "/about?page=2", http.StatusMovedPermanently},
		{http.MethodHead, "/about/", "/about", http.StatusMovedPermanently},
		{http.MethodPost, "/about/", "/about", http.StatusPermanentRedirect},
		{http.MethodGet, "/rye", "/rye/", http.StatusMovedPermanently},
		{http.MethodGet, "/tasks/12/", "/tasks/12", http.StatusMovedPermanently},
	}
	for _, test := range cases {
		recorder := send(t, routedShop(), test.method, test.path)
		if recorder.Code != test.status || recorder.Header().Get("Location") != test.location {
			t.Errorf("%s %s: %d to %q, want %d to %q", test.method, test.path, recorder.Code, recorder.Header().Get("Location"), test.status, test.location)
		}
	}
}

func TestBothSlashFormsDeclaredAnswerApart(t *testing.T) {
	for path, want := range map[string]string{"/both": "both GET", "/both/": "both slash GET"} {
		if body := send(t, routedShop(), http.MethodGet, path).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: %s", path, body)
		}
	}
}

func TestAVariableMatchesItsPattern(t *testing.T) {
	if body := send(t, routedShop(), http.MethodGet, "/tasks/12").Body.String(); !strings.Contains(body, "task GET") {
		t.Errorf("a number: %s", body)
	}
	recorder := send(t, routedShop(), http.MethodGet, "/tasks/twelve")
	if recorder.Code != http.StatusNotFound || !strings.Contains(recorder.Body.String(), "Not Found") {
		t.Errorf("a word: %d %s", recorder.Code, recorder.Body)
	}
}

func TestWhatIsDeclaredFirstWinsAPath(t *testing.T) {
	for path, want := range map[string]string{
		"/about":           "about GET", // a page over a file at its path
		"/rye/":            "rye GET",
		"/public/logo.svg": "<svg></svg>", // a file beside the shared files
		"/favicon.ico":     "icon",        // a file over the empty icon
		"/tasks/7/raw.txt": "raw",
	} {
		if body := send(t, routedShop(), http.MethodGet, path).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: %q, want %q", path, body, want)
		}
	}
	if recorder := send(t, routedShop(), http.MethodGet, "/images/{odd}.png"); recorder.Code != http.StatusNotFound {
		t.Errorf("a file whose name has braces: %d", recorder.Code)
	}
}

func TestAnOperationAndAPageShareAPath(t *testing.T) {
	if body := send(t, routedShop(), http.MethodGet, "/api/books/1").Body.String(); body != "book operation" {
		t.Errorf("GET: %s", body)
	}
	if body := send(t, routedShop(), http.MethodGet, "/books/1").Body.String(); !strings.Contains(body, "book page GET") {
		t.Errorf("the page: %s", body)
	}
}

func TestSlashForms(t *testing.T) {
	for path, want := range map[string]string{"/about": "/about/", "/rye/": "/rye", "/posts/{slug}": "/posts/{slug}/", "/": "", "/files/{path:.+}": ""} {
		if got, _ := otherSlashForm(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}
