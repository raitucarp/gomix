package site

import (
	"strings"
	"testing"
)

// A rule set holds the plain declarations, then each variant as a rule of
// its own, indented.
func TestRuleSet(t *testing.T) {
	got := RuleSet(".example", Rotate(45), Hover(Scale(110)), Md(Rotate(90)))
	for _, want := range []string{
		".example {\n  rotate: 45deg;\n}",
		"@media (hover: hover) {\n  .example:hover {\n    --scale-x: 110%;",
		"@media (width >= 48rem) {\n  .example {\n    rotate: 90deg;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rule set:\n%s\nwant it to contain:\n%s", got, want)
		}
	}
}
