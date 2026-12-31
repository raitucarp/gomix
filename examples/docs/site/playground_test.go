package site

import "testing"

func TestMethodName(t *testing.T) {
	for _, test := range []struct{ key, value, want string }{
		{"size", "sm", "SizeSm"},
		{"size", "2xs", "Size2xs"},
		{"variant", "solid", "VariantSolid"},
		{"palette", "cyan", "PaletteCyan"},
		{"placement", "top-start", "PlacementTopStart"},
	} {
		if got := methodName(test.key, test.value); got != test.want {
			t.Errorf("methodName(%q, %q) = %q, want %q", test.key, test.value, got, test.want)
		}
	}
}

// A component page with no examples has nothing to play with.
func TestNoPlaygroundWithoutExamples(t *testing.T) {
	if _, found := playgroundFor(ComponentPage{Name: "Button"}); found {
		t.Error("a page with no examples got a playground")
	}
}

func TestTabValue(t *testing.T) {
	if got := tabValue("addon/math_examples.go"); got != "addon-math-examples-go" {
		t.Errorf("tabValue = %q", got)
	}
}
