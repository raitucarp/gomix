package components

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sharedStates are state attributes that several components set on their
// own elements: Tabs marks its selected panel data-selected, a collapsible
// is data-state=open, and so on.
var sharedStates = []string{"data-selected", "data-state", "data-highlighted", "data-checked", "data-open",
	"aria-selected", "aria-checked", "aria-expanded", "aria-pressed"}

// ancestorRule finds a recipe rule that styles a part by an attribute of
// any element round it: In(SelectorParam("[...]"), ...).
var ancestorRule = regexp.MustCompile(`In\(SelectorParam\("([^"]*)"\)`)

// TestStateRulesNameTheirComponent keeps a rule keyed on a shared state
// from matching another component's element: a Select inside a selected
// tab once showed a tick on every option. Such a rule names the element
// it means with data-scope.
func TestStateRulesNameTheirComponent(t *testing.T) {
	recipes, err := filepath.Glob("*/recipe*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range recipes {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range ancestorRule.FindAllStringSubmatch(string(source), -1) {
			selector := match[1]
			if strings.Contains(selector, "data-scope=") {
				continue
			}
			for _, state := range sharedStates {
				if strings.Contains(selector, "["+state) {
					t.Errorf("%s: %q matches any element with %s; name the component's own with data-scope", path, selector, state)
				}
			}
		}
	}
}
