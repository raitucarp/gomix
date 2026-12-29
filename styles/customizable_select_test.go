package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

func TestCustomizableSelectPseudoElements(t *testing.T) {
	rules := strings.Join(Rules(theme.Default, ".field",
		AppearanceBaseSelect(),
		SelectPicker(AppearanceBaseSelect()),
		SelectPickerIcon(Hidden()),
		OptionCheckmark(Hidden()),
	), "\n")
	for _, want := range []string{
		".field{appearance:base-select}",
		".field::picker(select){appearance:base-select}",
		".field::picker-icon{display:none}",
		".field::checkmark{display:none}",
	} {
		if !strings.Contains(rules, want) {
			t.Errorf("rules lack %s:\n%s", want, rules)
		}
	}
}
