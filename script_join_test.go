package gomix

import (
	"reflect"
	"testing"
)

// The app's scripts join into one file, but a script in strict mode keeps
// its own, so the scripts after it stay as they were.
func TestJoinScripts(t *testing.T) {
	raw := func(contents string) script { return script{kind: scriptRaw, data: contents} }
	got := joinScripts([]script{
		raw("let first = 1"),
		{kind: scriptUrl, data: "https://example.com/library.js"},
		raw("let second = 2"),
		raw("// Strict.\n'use strict'; let third = 3"),
		raw("let fourth = 4"),
	})
	want := []string{"let first = 1\n;\nlet second = 2", "// Strict.\n'use strict'; let third = 3", "let fourth = 4"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
