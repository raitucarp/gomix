package ui

import (
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// assertValidCSS fails the test if out does not parse as a stylesheet.
func assertValidCSS(t *testing.T, out string) {
	t.Helper()
	p := css.NewParser(parse.NewInputString(out), false)
	for {
		gt, _, _ := p.Next()
		if gt == css.ErrorGrammar {
			if err := p.Err(); err != nil && err.Error() != "EOF" {
				t.Fatalf("invalid CSS: %v\n%s", err, out)
			}
			return
		}
	}
}

// assertOrder fails the test unless each of wants appears in out, in order.
func assertOrder(t *testing.T, out string, wants ...string) {
	t.Helper()
	at := 0
	for _, want := range wants {
		i := strings.Index(out[at:], want)
		if i < 0 {
			t.Fatalf("want %q after position %d in:\n%s", want, at, out)
		}
		at += i + len(want)
	}
}
