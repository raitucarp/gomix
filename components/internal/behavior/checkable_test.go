package behavior

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestCheckableScriptIsBundled(t *testing.T) {
	script, err := Script()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"data-readonly", "data-indeterminate", "indeterminate"} {
		if !strings.Contains(script, want) {
			t.Errorf("bundle lacks the checkable script (%s)", want)
		}
	}
}

func TestCheckableAttributes(t *testing.T) {
	input := element.Input().Element()
	CheckableReadOnly(input)
	CheckableIndeterminate(input)
	assertAttributes(t, input, map[string]string{
		"data-readonly":      "",
		"aria-readonly":      "true",
		"data-indeterminate": "",
	})
	if !strings.Contains(input.Render(), "data-indeterminate") {
		t.Errorf("indeterminate attribute missing: %s", input.Render())
	}
}
