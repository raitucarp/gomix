package gomix

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// tagging is middleware that adds a header naming itself, so a test can
// see which middleware a request passed through, and in what order.
func tagging(name string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Add("X-Passed", name)
			next.ServeHTTP(writer, request)
		})
	}
}

func textPage(text string) AppParam {
	return PageComponent(func(page *Page) components.IsComponent { return element.Text(text) })
}

func TestPageMiddlewareWrapsThePageAndThePagesUnderIt(t *testing.T) {
	handler := AppHandler(Web(
		PageAt("/", textPage("home")),
		PageAt("/account", textPage("account"), PageMiddleware(tagging("outer")),
			PageAt("/account/settings", textPage("settings"), PageMiddleware(tagging("inner"))),
		),
	))
	cases := map[string][]string{
		"/":                 nil,
		"/account":          {"outer"},
		"/account/settings": {"outer", "inner"},
	}
	for path, want := range cases {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if got := recorder.Header().Values("X-Passed"); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s passed through %v, want %v", path, got, want)
		}
	}
}

func TestFragmentMiddlewareWrapsTheFragment(t *testing.T) {
	handler := AppHandler(Web(
		FragmentAt("/parts/count", FragmentComponent(func(fragment *Fragment) components.IsComponent {
			return element.Text("3")
		}), FragmentMiddleware(tagging("fragment"))),
	))
	request := httptest.NewRequest(http.MethodGet, "/parts/count", nil)
	request.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if got := recorder.Header().Get("X-Passed"); got != "fragment" {
		t.Errorf("the fragment passed through %q", got)
	}
}

func TestServerMiddlewareWrapsEveryRequest(t *testing.T) {
	handler := AppHandler(
		ServerMiddleware(tagging("first"), tagging("second")),
		Web(PageAt("/", textPage("home"))),
	)
	for _, path := range []string{"/", "/missing"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if got := strings.Join(recorder.Header().Values("X-Passed"), ","); got != "first,second" {
			t.Errorf("%s passed through %s", path, got)
		}
	}
}

func TestLayersRunInTheirOrderWhateverTheDeclaration(t *testing.T) {
	app := newApplication()
	app.addLayer(layerOwnMiddleware, tagging("own"))
	app.addLayer(layerTelemetry, tagging("telemetry"))
	app.addLayer(layerSessions, tagging("sessions"))
	recorder := httptest.NewRecorder()
	app.wrapLayers(http.NotFoundHandler()).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := strings.Join(recorder.Header().Values("X-Passed"), ","); got != "telemetry,sessions,own" {
		t.Errorf("layers ran as %s", got)
	}
}

func TestADocumentRewriteChangesThePageForItsRequest(t *testing.T) {
	marking := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			next.ServeHTTP(writer, withDocumentRewrite(request, func(root *html.Node) {
				for node := range root.Descendants() {
					if node.Type == html.ElementNode && node.Data == "body" {
						setNodeAttribute(node, "data-marked", "yes")
					}
				}
			}))
		})
	}
	handler := AppHandler(ServerMiddleware(marking), Web(PageAt("/", textPage("home"))))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(recorder.Body.String(), "data-marked=yes") {
		t.Errorf("the page was not rewritten: %s", recorder.Body.String())
	}
}

func TestAHookedResponseRunsItsHooksOnceBeforeTheHeader(t *testing.T) {
	recorder := httptest.NewRecorder()
	runs := 0
	writer := hookResponse(recorder, func() {
		runs++
		recorder.Header().Set("X-Hooked", "yes")
	})
	writer = hookResponse(writer, func() { runs++ })
	writer.WriteHeader(http.StatusAccepted)
	writer.Write([]byte("done"))
	writer.(*hookedResponse).finish()
	if runs != 2 || recorder.Header().Get("X-Hooked") != "yes" || recorder.Code != http.StatusAccepted {
		t.Errorf("runs = %d, header %q, status %d", runs, recorder.Header().Get("X-Hooked"), recorder.Code)
	}
	if http.NewResponseController(writer).Flush() != nil {
		t.Error("a hooked response cannot be flushed")
	}
}
