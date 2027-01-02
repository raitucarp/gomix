package alias

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestUsedNamesLeaveOutMembersAndDeclaredNames checks that selected names,
// field names, parameter names, method names and external tests do not count
// as uses, while the names in types, bodies and package tests do.
func TestUsedNamesLeaveOutMembersAndDeclaredNames(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("app.go", `package app

type Card struct {
	Size Spacing
}

func (card *Card) Padding(Gap Spacing) *Card {
	card.Size = Rem(1)
	return card.Margin()
}
`)
	write("app_test.go", "package app\n\nvar _ = Px(2)\n")
	write("outside_test.go", "package app_test\n\nvar _ = Em(3)\n")
	write("alias.go", "package app\n\nvar Old = 1\n")

	used, err := usedNames(directory, "alias.go", "app", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Spacing", "Rem", "Px", "Card"} {
		if !used[name] {
			t.Errorf("%s is used but was not found", name)
		}
	}
	for _, name := range []string{"Size", "Gap", "Padding", "Margin", "Em", "Old"} {
		if used[name] {
			names := make([]string, 0, len(used))
			for found := range used {
				names = append(names, found)
			}
			slices.Sort(names)
			t.Errorf("%s counted as used; found %v", name, names)
		}
	}
}
