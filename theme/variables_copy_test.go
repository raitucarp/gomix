package theme

import "testing"

// The copy holds the theme's variables, and changing it leaves the theme
// alone.
func TestVariablesAreACopy(t *testing.T) {
	theme := CreateTheme("copy", Variable(Radius, "md", "0.5rem"))
	copied := theme.Variables()
	if copied[Radius]["md"] != "0.5rem" {
		t.Fatalf("copy: %v", copied)
	}
	copied[Radius]["md"] = "1rem"
	if theme.Variables()[Radius]["md"] != "0.5rem" {
		t.Error("changing the copy changed the theme")
	}
}

// Conditional variables come back by condition, and a condition the theme
// never used gives none.
func TestConditionalVariables(t *testing.T) {
	theme := CreateTheme("copy", DarkVariable(Color, "page", "#111"))
	if got := theme.ConditionalVariables(DarkMode)[Color]["page"]; got != "#111" {
		t.Errorf("dark page colour: %q", got)
	}
	if got := theme.ConditionalVariables("@media print"); len(got) != 0 {
		t.Errorf("unused condition: %v", got)
	}
}
