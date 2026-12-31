package components

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestCompId(t *testing.T) {
	component := &Comp{El: element.Div().Element()}
	if got := component.Id("portal-target").El.GetAttribute("id"); got != "portal-target" {
		t.Errorf("id = %q, want portal-target", got)
	}
}
