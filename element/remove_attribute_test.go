package element

import "testing"

func TestRemoveAttribute(t *testing.T) {
	el := Div().Element()
	el.AddAttribute("name", "group")
	el.AddAttribute("id", "x")
	el.RemoveAttribute("name")
	el.RemoveAttribute("missing")
	if got := el.GetAttribute("name"); got != "" {
		t.Errorf("name still set: %q", got)
	}
	if got := el.GetAttribute("id"); got != "x" {
		t.Errorf("other attribute lost: %q", got)
	}
}
