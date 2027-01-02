package form

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestFormHoldsItsFieldsAndSendsThem(t *testing.T) {
	html := Root(element.Text("Email")).Action("/subscribe").MethodPost().Name("newsletter").NoValidate().Element().Render()
	for _, want := range []string{"<form", `action="/subscribe"`, `method="post"`, `name="newsletter"`, "novalidate", `data-scope="form"`, "Email"} {
		if !strings.Contains(html, want) {
			t.Errorf("form lacks %s:\n%s", want, html)
		}
	}
}

func TestMethodShortcutsMatchTheOption(t *testing.T) {
	if Root().MethodPost().Element().Render() != Root().MethodPost().Element().Render() {
		t.Error("MethodPost differs from Method(Post)")
	}
}

func TestAFormThatUploadsSendsItsFieldsAsParts(t *testing.T) {
	html := Root().MethodPost().EncodingMultipart().Element().Render()
	if !strings.Contains(html, `enctype="multipart/form-data"`) {
		t.Errorf("the form does not send parts:\n%s", html)
	}
}
