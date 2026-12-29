package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestPage_MinifierKeepsInlineWhitespace(t *testing.T) {
	app := newApplication(Web(
		PageAt("/", PageComponent(func(page *Page) components.IsComponent {
			return element.Div(
				element.Div(element.Text("block")),
				element.Span(),
				element.Text(" after an empty span"),
				element.P(element.Span(element.Text("a")), element.Text(" b")),
			)
		})),
	))

	body := get(t, app.getMuxRouter(), "/").Body.String()

	for _, want := range []string{"</span> after an empty span", "<span>a</span> b"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q:\n%s", want, body)
		}
	}
}

func TestPage_StylesheetIsMinified(t *testing.T) {
	app := newApplication(Web(PageAt("/")))

	css := pageStyle(t, get(t, app.getMuxRouter(), "/").Body.String())

	if strings.Contains(css, "\n") || strings.Contains(css, "; ") {
		t.Errorf("stylesheet is not minified:\n%.400s", css)
	}
}
