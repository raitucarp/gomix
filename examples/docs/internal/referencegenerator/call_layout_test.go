package main

import "testing"

// A long call gets one argument a line; a short one, and a string holding
// commas or parentheses, stay as they are.
func TestLayOutCall(t *testing.T) {
	if got := layOutCall(`Z(10)`, 0); got != `Z(10)` {
		t.Errorf("short call laid out as %q", got)
	}
	got := layOutCall(`P(Text("Ferries, (at dawn), cross the harbour")).Element().Style(MaxW(64), Leading(4))`, 0)
	want := "P(Text(\"Ferries, (at dawn), cross the harbour\")).Element().Style(\n\tMaxW(64),\n\tLeading(4),\n)"
	if got != want {
		t.Errorf("long call laid out as\n%s\nwant\n%s", got, want)
	}
}
