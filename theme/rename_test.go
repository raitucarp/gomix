package theme

import "testing"

// An extended theme takes the new name and leaves the original's alone.
func TestRename(t *testing.T) {
	renamed := Extend(Default, Rename("harbour"))
	if renamed.Name() != "harbour" {
		t.Errorf("renamed: %q", renamed.Name())
	}
	if Default.Name() == "harbour" {
		t.Error("renaming changed the default theme")
	}
}
