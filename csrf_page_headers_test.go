package gomix_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/utility"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// headersPage serves a page whose layout gives htmx the headers on its
// own body, inherited or not, under the forgery check.
func headersPage(inherited bool, headers map[string]string) http.Handler {
	body := components.Component(element.Body(element.Element(utility.Slot())))
	builder := htmx.Htmx(body)
	if inherited {
		builder.Inherited()
	}
	builder.Headers(headers)
	return gomix.AppHandler(
		gomix.CSRFProtection(),
		gomix.Web(
			gomix.Layout(body),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.P(element.Text("harbour times"))
			})),
		),
	)
}

// bodiesOf are the body elements of a page.
func bodiesOf(t *testing.T, page string) []*html.Node {
	t.Helper()
	document, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	var bodies []*html.Node
	for node := range document.Descendants() {
		if node.Type == html.ElementNode && node.Data == "body" {
			bodies = append(bodies, node)
		}
	}
	return bodies
}

func TestAPageWritesItsHeadersAndTheTokenOnceOnOneBody(t *testing.T) {
	for _, inherited := range []bool{true, false} {
		recorder := httptest.NewRecorder()
		headersPage(inherited, map[string]string{"X-Trace": "on", "X-Theme": "dark"}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		page := recorder.Body.String()
		if count := strings.Count(page, "<body"); count != 1 {
			t.Fatalf("inherited %v: the page writes %d bodies: %s", inherited, count, page)
		}
		if count := strings.Count(page, "hx-headers"); count != 1 {
			t.Fatalf("inherited %v: the page writes hx-headers %d times: %s", inherited, count, page)
		}
		bodies := bodiesOf(t, page)
		if len(bodies) != 1 {
			t.Fatalf("inherited %v: the page has %d bodies", inherited, len(bodies))
		}
		var written string
		for _, attribute := range bodies[0].Attr {
			if attribute.Key == "hx-headers:inherited" {
				written = attribute.Val
			}
		}
		headers := map[string]string{}
		if err := json.Unmarshal([]byte(written), &headers); err != nil {
			t.Fatalf("inherited %v: the headers %q are not JSON: %v", inherited, written, err)
		}
		if len(headers) != 3 || headers["X-Trace"] != "on" || headers["X-Theme"] != "dark" || headers[string(gomix.HeaderCSRFToken)] == "" {
			t.Errorf("inherited %v: the body's headers are %v", inherited, headers)
		}
		if !strings.Contains(page, "harbour times") {
			t.Errorf("inherited %v: the page lost its content: %s", inherited, page)
		}
	}
}
