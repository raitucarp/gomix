package gomix_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestAnAppWithAlpineMayRunTextAsCode(t *testing.T) {
	handler := gomix.AppHandler(
		gomix.ContentSecurity(gomix.NewContentSecurityPolicy()),
		gomix.Web(
			gomix.WebAddons(alpinejs.Core()),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("alpine")
			})),
		),
	)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if header := recorder.Header().Get("Content-Security-Policy"); !strings.Contains(header, "'unsafe-eval'") {
		t.Errorf("Alpine cannot run under %s", header)
	}
}
