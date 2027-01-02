package htmx_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

func TestAPageInAnotherLanguageConnectsInItsLanguage(t *testing.T) {
	handler := gomix.AppHandler(gomix.Web(
		gomix.SiteLanguages(i18n.English, i18n.Indonesian),
		gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
			room := element.Div()
			htmx.Htmx(room).ConnectSocket("/ws/rooms/1")
			prices := element.Div()
			htmx.Htmx(prices).ConnectEventStream("/events/prices")
			return element.Div(room, prices)
		})),
	))
	cases := map[string][]string{
		"/":    {"hx-ws:connect=/ws/rooms/1", "hx-sse:connect=/events/prices"},
		"/id/": {"hx-ws:connect=/id/ws/rooms/1", "hx-sse:connect=/id/events/prices"},
	}
	for path, wants := range cases {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		body, _ := io.ReadAll(recorder.Body)
		for _, want := range wants {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
	}
}
