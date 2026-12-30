package hstack

import (
	"strings"
	"testing"
)

func TestHStackIsACentredRow(t *testing.T) {
	html := Root(Text("Ada"), Text("Admin")).Element().Render()
	for _, want := range []string{`class="gomix-stack"`, `data-direction="row"`, `data-align="center"`} {
		if !strings.Contains(html, want) {
			t.Errorf("hstack lacks %s:\n%s", want, html)
		}
	}
}
