package theme

import "testing"

// A variable set once has that value, a Custom variable of the same name
// wins, and a variable not set, or changed in dark mode, has no fixed
// value.
func TestFixedValue(t *testing.T) {
	theme := CreateTheme("fixed",
		Variable(Shadow, "sm", "0 1px 2px black"),
		Variable(Shadow, "md", "0 2px 4px black"),
		Variable(Custom, "shadow-md", "0 3px 6px black"),
		Variable(Shadow, "lg", "0 4px 8px black"),
		DarkVariable(Shadow, "lg", "0 4px 8px white"),
	)
	cases := []struct {
		class     string
		want      string
		wantFound bool
	}{
		{"sm", "0 1px 2px black", true},
		{"md", "0 3px 6px black", true},
		{"lg", "", false},
		{"xl", "", false},
	}
	for _, c := range cases {
		got, found := theme.FixedValue(Shadow, c.class)
		if got != c.want || found != c.wantFound {
			t.Errorf("FixedValue(Shadow, %q) = %q, %v; want %q, %v", c.class, got, found, c.want, c.wantFound)
		}
	}
}

// A nil theme, as an element's style outside a recipe has, gives no fixed
// value, so the style reads the variable.
func TestFixedValueOfNoTheme(t *testing.T) {
	var none *Theme
	if got, found := none.FixedValue(Shadow, "sm"); found || got != "" {
		t.Errorf("a nil theme gives %q, %v", got, found)
	}
}
