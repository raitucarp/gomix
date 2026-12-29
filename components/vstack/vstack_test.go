package vstack

import (
	"strings"
	"testing"
)

func TestVStackIsACentredColumn(t *testing.T) {
	html := Root(Text("No messages"), Text("New messages show up here.")).Element().Render()
	for _, want := range []string{`class="gomix-stack"`, `data-direction="column"`, `data-align="center"`} {
		if !strings.Contains(html, want) {
			t.Errorf("vstack lacks %s:\n%s", want, html)
		}
	}
}
