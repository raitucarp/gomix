package theme

import (
	"strings"
	"testing"
)

// TestDefaultDefinesTailwindTokens checks tokens the utilities read, with
// the values Tailwind CSS v4 gives them.
func TestDefaultDefinesTailwindTokens(t *testing.T) {
	css := Default.RawCSS()
	for _, want := range []string{
		"--text-sm:0.875rem;",
		"--text-sm--line-height:calc(1.25 / 0.875);",
		"--text-base:1rem;",
		"--text-base--line-height:calc(1.5 / 1);",
		"--ease-in:cubic-bezier(0.4, 0, 1, 1);",
		"--ease-out:cubic-bezier(0, 0, 0.2, 1);",
		"--ease-in-out:cubic-bezier(0.4, 0, 0.2, 1);",
		"--default-transition-duration:150ms;",
		"--default-transition-timing-function:cubic-bezier(0.4, 0, 0.2, 1);",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("default theme lacks %q", want)
		}
	}
}
