package analytics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raitucarp/gomix/addons/analytics"
)

// ConsentOf reads the visitor's answer from the cookie, and nothing else.
func TestConsentOf(t *testing.T) {
	for value, want := range map[string]analytics.Consent{
		"granted": analytics.ConsentGranted,
		"denied":  analytics.ConsentDenied,
		"maybe":   analytics.ConsentUnasked,
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.AddCookie(&http.Cookie{Name: analytics.ConsentCookie, Value: value})
		if got := analytics.ConsentOf(request); got != want {
			t.Errorf("cookie %q read as %q", value, got)
		}
	}
	if got := analytics.ConsentOf(httptest.NewRequest(http.MethodGet, "/", nil)); got != analytics.ConsentUnasked {
		t.Errorf("no cookie read as %q", got)
	}
}
