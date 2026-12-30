package element

import "testing"

// Img and Col take no children, constructors that once took one child
// take any number, and a nil child is skipped.
func TestConstructorChildren(t *testing.T) {
	if got := Img().Src("/ferry.png").Render(); got != `<img src="/ferry.png"/>` && got != `<img src="/ferry.png">` {
		t.Errorf("Img renders %s", got)
	}
	if got := Label(Text("Email "), Strong(Text("required"))).Render(); got != `<label>Email <strong>required</strong></label>` {
		t.Errorf("Label renders %s", got)
	}
	if got := ColGroup(Col(), Col().Span(2)).Render(); got != `<colgroup><col/><col span="2"/></colgroup>` && got != `<colgroup><col><col span="2"></colgroup>` {
		t.Errorf("ColGroup renders %s", got)
	}
	if got := Div(nil, Text("kept")).Render(); got != `<div>kept</div>` {
		t.Errorf("Div with a nil child renders %s", got)
	}
}
