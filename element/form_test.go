package element_test

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/field"
	"github.com/raitucarp/gomix/components/input"
	"github.com/raitucarp/gomix/element"
)

func TestFormRendersComponentsAsChildren(t *testing.T) {
	html := element.Form(
		field.Root(field.Label(element.Text("Email")), input.Root().Name("email")),
		button.Root(element.Text("Send")),
	).Action("/subscribe").Render()

	if !strings.HasPrefix(html, `<form action="/subscribe">`) || !strings.HasSuffix(html, "</form>") {
		t.Fatalf("not a form: %s", html)
	}
	email, send := strings.Index(html, "Email"), strings.Index(html, "Send")
	if email < 0 || send < email || !strings.Contains(html, `name="email"`) {
		t.Errorf("form lacks its field and button, in order: %s", html)
	}
}
