package gomix

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// classPattern matches the class attribute of an element.
var classPattern = regexp.MustCompile(`class="?([^">]+)"?`)

// assertStyled checks that css has a rule with declaration whose class is on
// the element markup that holds text.
func assertStyled(t *testing.T, body string, css string, declaration string, text string) {
	t.Helper()
	start := strings.Index(css, declaration)
	if start < 0 {
		t.Fatalf("css lacks %s:\n%s", declaration, css)
	}
	selector := css[strings.LastIndex(css[:start], ".")+1 : strings.LastIndex(css[:start], "{")]

	end := strings.Index(body, ">"+text)
	if end < 0 {
		t.Fatalf("markup lacks %q:\n%s", text, body)
	}
	tag := body[strings.LastIndex(body[:end], "<"):end]
	if strings.Count(tag, "class=") != 1 {
		t.Fatalf("want one class attribute on %s", tag)
	}
	classes := strings.Fields(classPattern.FindStringSubmatch(tag)[1])
	for _, class := range classes {
		if class == selector {
			return
		}
	}
	t.Errorf("%s lacks class %s of %s", tag, selector, declaration)
}

func TestPage_StylesOfAFragmentReachItsChildren(t *testing.T) {
	app := newApplication(Web(
		PageAt("/", PageComponent(func(page *Page) components.IsComponent {
			fragment := element.Fragment(
				element.Span(element.Text("first")).Element().Class("own").Style(styles.CSSProperty("color", "red")),
				element.Span(element.Text("second")),
			)
			fragment.Element().Style(styles.CSSProperty("margin", "3px"))
			return element.Div(fragment, element.Fragment(element.Span(element.Text("third"))))
		})),
	))

	body := get(t, app.getMuxRouter(), "/").Body.String()
	css := pageStyle(t, body)

	assertStyled(t, body, css, "color:red", "first")
	assertStyled(t, body, css, "margin:3px", "first")
	assertStyled(t, body, css, "margin:3px", "second")
	if strings.Contains(body, "<fragment") {
		t.Errorf("a fragment was rendered:\n%s", body)
	}
}

func TestFragment_ResponseCarriesItsStyles(t *testing.T) {
	app := newApplication(Web(
		FragmentAt("/more", FragmentComponent(func(fragment *Fragment) components.IsComponent {
			return element.Div(element.Text("loaded")).Element().Style(styles.CSSProperty("color", "blue"))
		})),
	))

	request := httptest.NewRequest(http.MethodGet, "/more", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	app.getMuxRouter().ServeHTTP(response, request)
	body := response.Body.String()

	if strings.Contains(body, "data-style") || strings.Contains(body, "data-classname") {
		t.Errorf("utility styles were left as attributes:\n%s", body)
	}
	assertStyled(t, body, pageStyle(t, body), "color:blue", "loaded")
}
