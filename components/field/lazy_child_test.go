package field

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

// freshControl builds a new element around the same input on every call,
// as the components built on demand do.
type freshControl struct {
	input *element.HtmlElement
}

func (control freshControl) Element() *element.HtmlElement {
	return element.Div(control.input).Element()
}

// The control a field labels is the one it holds, even when the child
// builds its element on each call.
func TestFieldLabelsTheControlItHolds(t *testing.T) {
	input := element.Input().Element()
	html := Root(Label(element.Text("Guests")), freshControl{input: input}).Element().Render()
	identifier := input.GetAttribute("id")
	if identifier == "" || !strings.Contains(html, `for="`+identifier+`"`) || strings.Count(html, "<input") != 1 {
		t.Errorf("field does not label the input it holds (id %q):\n%s", identifier, html)
	}
}
