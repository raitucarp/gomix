package site

import (
	"strings"
	"testing"
)

// Choose names the method a method expression calls, writes each number
// as its argument, and calls the method with it.
func TestChooseCallsTheMethodWithEachNumber(t *testing.T) {
	choice := Choose("Columns", (*SimpleGridRootComponent).Columns, 2, 3)
	if len(choice.axis.choices) != 2 {
		t.Fatalf("got %d choices, want 2", len(choice.axis.choices))
	}
	for _, picked := range choice.axis.choices {
		if picked.method != "Columns" {
			t.Errorf("method = %q, want Columns", picked.method)
		}
	}
	grid := func() IsComponent { return SimpleGrid(Text("a"), Text("b"), Text("c")) }
	two := combined(grid, []playgroundChoice{choice.axis.choices[0]}).component.Element().Render()
	three := combined(grid, []playgroundChoice{choice.axis.choices[1]}).component.Element().Render()
	if two == three || !strings.Contains(three, "3") {
		t.Errorf("the choices render the same grid, or not the one asked for:\n%s\n%s", two, three)
	}
	if choice.axis.choices[1].arguments != "3" {
		t.Errorf("arguments = %q, want 3", choice.axis.choices[1].arguments)
	}
}
