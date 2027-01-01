package form

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestFormHoldsItsFieldsAndSendsThem(t *testing.T) {
	html := Root(element.Text("Email")).Action("/subscribe").Method(Post).Name("newsletter").NoValidate().Element().Render()
	for _, want := range []string{"<form", `action="/subscribe"`, `method="post"`, `name="newsletter"`, "novalidate", `data-scope="form"`, "Email"} {
		if !strings.Contains(html, want) {
			t.Errorf("form lacks %s:\n%s", want, html)
		}
	}
}

func TestMethodShortcutsMatchTheOption(t *testing.T) {
	if Root().MethodPost().Element().Render() != Root().Method(Post).Element().Render() {
		t.Error("MethodPost differs from Method(Post)")
	}
}
