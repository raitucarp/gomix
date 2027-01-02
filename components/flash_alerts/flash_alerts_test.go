package flash_alerts_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/flash_alerts"
	"github.com/raitucarp/gomix/element"
)

func TestAFlashMessageShowsOnceOnTheNextPage(t *testing.T) {
	handler := gomix.AppHandler(gomix.Sessions(), gomix.Web(
		gomix.PageAt("/save", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
			gomix.Flash(page).Success("Saved your post.").Error("The picture was too large.")
			return element.Text("saving")
		})),
		gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
			return element.Div(flash_alerts.Root(page), element.Text("home"))
		})),
	))
	var cookies []*http.Cookie
	load := func(path string) string {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if given := recorder.Result().Cookies(); len(given) > 0 {
			cookies = given
		}
		return recorder.Body.String()
	}
	load("/save")
	body := load("/")
	for _, want := range []string{"Saved your post.", "data-status=success", "The picture was too large.", "data-status=error", "role=alert"} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %s: %s", want, body)
		}
	}
	if again := load("/"); strings.Contains(again, "Saved your post.") {
		t.Error("a flash message showed twice")
	}
}
