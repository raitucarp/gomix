package gomix

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// redirectingSite answers a form at /book, and keeps pages that have
// moved, in English and Indonesian.
func redirectingSite() *Application {
	return newApplication(Web(
		SiteLanguages(i18n.English, i18n.Indonesian),
		PageAt("/book", PageComponent(func(page *Page) components.IsComponent {
			if page.Request().Method == http.MethodPost {
				return page.Redirect("/booked")
			}
			return element.P(element.Text("form"))
		})),
		PageAt("/booked", PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("booked")) })),
		PageAt("/moved", PageComponent(func(page *Page) components.IsComponent { return page.Redirect("/booked").Permanent() })),
		PageAt("/elsewhere", PageComponent(func(page *Page) components.IsComponent { return page.Redirect("/booked").Temporary() })),
		PageAt("/swapped", PageComponent(func(page *Page) components.IsComponent { return page.Redirect("/booked").WithoutReload() })),
		PageAt("/away", PageComponent(func(page *Page) components.IsComponent { return page.Redirect("https://example.com/") })),
	))
}

// askRedirecting asks the site for path, as htmx does when fromHtmx holds.
func askRedirecting(t *testing.T, site http.Handler, method string, path string, fromHtmx bool) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	if fromHtmx {
		request.Header.Set(string(HeaderHtmxRequest), htmxRequestMark)
	}
	recorder := httptest.NewRecorder()
	site.ServeHTTP(recorder, request)
	return recorder
}

// A redirect answers with the status its method names and the address,
// in the language of the page, and leaves a link to it in the page.
func TestPageRedirectAnswersWithItsStatus(t *testing.T) {
	site := redirectingSite().handler()
	for _, test := range []struct {
		method, path string
		status       StatusCode
		location     string
	}{
		{http.MethodPost, "/book", StatusSeeOther, "/booked"},
		{http.MethodGet, "/moved", StatusPermanentRedirect, "/booked"},
		{http.MethodGet, "/elsewhere", StatusTemporaryRedirect, "/booked"},
		{http.MethodPost, "/id/book", StatusSeeOther, "/id/booked"},
		{http.MethodGet, "/id/away", StatusSeeOther, "https://example.com/"},
	} {
		answer := askRedirecting(t, site, test.method, test.path, false)
		if StatusCode(answer.Code) != test.status {
			t.Errorf("%s %s answered %d, want %d", test.method, test.path, answer.Code, test.status)
		}
		if location := answer.Header().Get(string(HeaderLocation)); location != test.location {
			t.Errorf("%s %s sent the reader to %q, want %q", test.method, test.path, location, test.location)
		}
		if !strings.Contains(answer.Body.String(), "href="+test.location) {
			t.Errorf("%s %s left no link to %s:\n%s", test.method, test.path, test.location, answer.Body.String())
		}
		if answer.Header().Get(string(HeaderVary)) != string(HeaderHtmxRequest) {
			t.Errorf("%s %s does not vary by htmx", test.method, test.path)
		}
	}
	if answer := askRedirecting(t, site, http.MethodGet, "/book", false); answer.Code != http.StatusOK || answer.Header().Get(string(HeaderLocation)) != "" {
		t.Errorf("a page that does not redirect answered %d to %q", answer.Code, answer.Header().Get(string(HeaderLocation)))
	}
}

// htmx would follow a redirect itself and swap in the page it lands on,
// so it is told where to go in its own headers instead.
func TestPageRedirectTellsHtmxWhereToGo(t *testing.T) {
	site := redirectingSite().handler()
	for _, test := range []struct {
		path   string
		header HeaderName
		other  HeaderName
		want   string
	}{
		{"/book", HeaderHtmxRedirect, HeaderHtmxLocation, "/booked"},
		{"/id/book", HeaderHtmxRedirect, HeaderHtmxLocation, "/id/booked"},
		{"/swapped", HeaderHtmxLocation, HeaderHtmxRedirect, "/booked"},
	} {
		answer := askRedirecting(t, site, http.MethodPost, test.path, true)
		if answer.Code != http.StatusOK {
			t.Errorf("%s answered htmx with %d", test.path, answer.Code)
		}
		if got := answer.Header().Get(string(test.header)); got != test.want {
			t.Errorf("%s: %s is %q, want %q", test.path, test.header, got, test.want)
		}
		if answer.Header().Get(string(test.other)) != "" || answer.Header().Get(string(HeaderLocation)) != "" {
			t.Errorf("%s answered htmx with more than %s: %v", test.path, test.header, answer.Header())
		}
	}
	if answer := askRedirecting(t, site, http.MethodGet, "/swapped", false); answer.Code != http.StatusSeeOther || answer.Header().Get(string(HeaderLocation)) != "/booked" {
		t.Errorf("without htmx, a redirect without reload answered %d to %q", answer.Code, answer.Header().Get(string(HeaderLocation)))
	}
}
