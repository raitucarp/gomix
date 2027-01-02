package gomix

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestAPolicyWritesItsDirectivesInOrder(t *testing.T) {
	policy := EmptyContentSecurityPolicy().
		ImageSource(PolicySources().None()).
		ImageSource(PolicySources().Self().Host("https://images.example.com")).
		ScriptSource(PolicySources().Self().Hash(element.SHA256Integrity([]byte("alert(1)")))).
		ObjectSource(PolicySources().None()).
		UpgradeInsecureRequests()
	want := "script-src 'self' 'sha256-bhHHL3z2vDgxUt0W3dWQOrprscmda2Y5pLsLg4GF+pI='; img-src 'self' https://images.example.com; object-src 'none'; upgrade-insecure-requests"
	if got := policy.String(); got != want {
		t.Errorf("policy =\n%s\nwant\n%s", got, want)
	}
}

func TestTheDefaultPolicyKeepsToTheSite(t *testing.T) {
	written := NewContentSecurityPolicy().String()
	for _, want := range []string{"default-src 'self'", "script-src 'self'", "style-src 'self'", "img-src 'self' data:", "object-src 'none'", "base-uri 'self'", "form-action 'self'", "frame-ancestors 'self'"} {
		if !strings.Contains(written, want) {
			t.Errorf("the default policy lacks %s: %s", want, written)
		}
	}
}

// policedPage writes an inline script and a style through the page's own
// stylesheet.
func policedApp(policy *ContentSecurityPolicy) http.Handler {
	return AppHandler(
		ContentSecurity(policy),
		Web(
			Scripts("https://cdn.example.com/library.js"),
			Stylesheets("https://fonts.googleapis.com/css2?family=Inter"),
			PageAt("/", PageComponent(func(page *Page) components.IsComponent {
				return element.Div(element.Script().Content("console.log(1)"), element.Text("policed"))
			})),
		),
	)
}

var noncePattern = regexp.MustCompile(`'nonce-([A-Za-z0-9+/]+)'`)

func TestEveryScriptAndStyleCarriesTheRequestsNonce(t *testing.T) {
	handler := policedApp(NewContentSecurityPolicy())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	header := recorder.Header().Get("Content-Security-Policy")
	match := noncePattern.FindStringSubmatch(header)
	if match == nil {
		t.Fatalf("the policy has no nonce: %s", header)
	}
	body := recorder.Body.String()
	scripts := strings.Count(body, "<script")
	if scripts < 2 || strings.Count(body, "nonce="+match[1]) < scripts+1 {
		t.Errorf("not every script and stylesheet carries the nonce %s: %s", match[1], body)
	}
	if !strings.Contains(body, `"inlineStyleNonce":"`+match[1]+`"`) {
		t.Errorf("htmx is not told the nonce: %s", body)
	}
	for _, want := range []string{"script-src 'self' https://cdn.example.com", "style-src 'self' https://fonts.googleapis.com", "font-src 'self' https://fonts.gstatic.com"} {
		if !strings.Contains(header, want) {
			t.Errorf("the policy lacks %s: %s", want, header)
		}
	}
	again := httptest.NewRecorder()
	handler.ServeHTTP(again, httptest.NewRequest(http.MethodGet, "/", nil))
	if noncePattern.FindStringSubmatch(again.Header().Get("Content-Security-Policy"))[1] == match[1] {
		t.Error("two requests got one nonce")
	}
}

func TestAReportOnlyPolicyReports(t *testing.T) {
	handler := policedApp(NewContentSecurityPolicy().ReportOnly().ReportTo("/csp-reports"))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Header().Get("Content-Security-Policy") != "" {
		t.Error("a report-only policy blocks")
	}
	if header := recorder.Header().Get("Content-Security-Policy-Report-Only"); !strings.Contains(header, "report-uri /csp-reports; report-to gomix-csp") {
		t.Errorf("report-only header = %s", header)
	}
	if endpoints := recorder.Header().Get("Reporting-Endpoints"); endpoints != `gomix-csp="/csp-reports"` {
		t.Errorf("Reporting-Endpoints = %s", endpoints)
	}
}

func TestAnEmptyPolicyLearnsNothingOfTheApp(t *testing.T) {
	handler := policedApp(EmptyContentSecurityPolicy().ScriptSource(PolicySources().Self()))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if header := recorder.Header().Get("Content-Security-Policy"); strings.Contains(header, "cdn.example.com") || !strings.HasPrefix(header, "script-src 'self' 'nonce-") {
		t.Errorf("policy = %s", header)
	}
}
