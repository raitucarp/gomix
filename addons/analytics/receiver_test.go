package analytics_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/analytics"
)

// Receiver reads what the beacon sends and refuses what it could not have
// sent.
func TestReceiver(t *testing.T) {
	var received []analytics.Hit
	receiver := analytics.Receiver(func(request *http.Request, hit analytics.Hit) {
		received = append(received, hit)
	})
	send := func(method string, body string) int {
		recorder := httptest.NewRecorder()
		receiver.ServeHTTP(recorder, httptest.NewRequest(method, "/hit", strings.NewReader(body)))
		return recorder.Code
	}

	if code := send(http.MethodPost, `{"kind":"pageview","path":"/shop/","referrer":"https://news.example/","campaign":"utm_source=spring-newsletter&utm_medium=email","language":"en-GB","screenWidth":390}`); code != http.StatusNoContent {
		t.Errorf("a page view was answered %d", code)
	}
	if code := send(http.MethodPost, `{"kind":"event","event":"sign_up","properties":{"plan":"team"},"path":"/pricing/"}`); code != http.StatusNoContent {
		t.Errorf("an event was answered %d", code)
	}
	for name, test := range map[string]struct {
		method string
		body   string
		want   int
	}{
		"a GET":                     {http.MethodGet, "", http.StatusMethodNotAllowed},
		"not JSON":                  {http.MethodPost, "hello", http.StatusBadRequest},
		"no kind":                   {http.MethodPost, `{"path":"/"}`, http.StatusBadRequest},
		"an event with no name":     {http.MethodPost, `{"kind":"event","path":"/"}`, http.StatusBadRequest},
		"a page view with no path":  {http.MethodPost, `{"kind":"pageview"}`, http.StatusBadRequest},
		"a page view with an event": {http.MethodPost, `{"kind":"pageview","event":"x","path":"/"}`, http.StatusBadRequest},
	} {
		if code := send(test.method, test.body); code != test.want {
			t.Errorf("%s was answered %d, want %d", name, code, test.want)
		}
	}

	if len(received) != 2 {
		t.Fatalf("recorded %d hits, want 2", len(received))
	}
	view, event := received[0], received[1]
	if view.Kind != analytics.HitPageView || view.Path != "/shop/" || view.ScreenWidth != 390 || view.Language != "en-GB" {
		t.Errorf("page view read as %+v", view)
	}
	if view.Campaign.Source != "spring-newsletter" || view.Campaign.Medium != analytics.MediumEmail {
		t.Errorf("campaign read as %+v", view.Campaign)
	}
	if view.Received.IsZero() {
		t.Error("the hit has no time")
	}
	if event.Kind != analytics.HitEvent || event.Event != analytics.EventSignUp || event.Properties[plan] != "team" {
		t.Errorf("event read as %+v", event)
	}
}
