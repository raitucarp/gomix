package alpinejs

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestEventString(t *testing.T) {
	cases := map[string]Event{
		"click.outside":               Click().Outside(),
		"keydown.escape.prevent.stop": Keydown().Key(KeyEscape).Prevent().Stop(),
		"input.debounce.300ms":        Input().Debounce(300),
		"my-event.window":             EventOf("my-event").Window(),
	}
	for want, event := range cases {
		if got := event.String(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestEventModifiersDoNotAlias(t *testing.T) {
	base := Keydown().Prevent()
	a, b := base.Key(KeyUp), base.Key(KeyDown)
	if a.String() != "keydown.prevent.up" || b.String() != "keydown.prevent.down" {
		t.Errorf("chained events share modifiers: %s, %s", a, b)
	}
}

func TestOnEventAndBindObject(t *testing.T) {
	el := element.Div().Element()
	Alpine(el).OnEvent(Click().Outside(), "open = false").BindObject("trigger")

	if got := el.GetAttribute("@click.outside"); got != "open = false" {
		t.Errorf("@click.outside = %q", got)
	}
	if got := el.GetAttribute("x-bind"); got != "trigger" {
		t.Errorf("x-bind = %q", got)
	}
}
