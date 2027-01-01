package vstack

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func TestVStackIsACentredColumn(t *testing.T) {
	html := Root(element.Text("No messages"), element.Text("New messages show up here.")).Element().Render()
	for _, want := range []string{`class="gomix-stack"`, `data-direction="column"`, `data-align="center"`} {
		if !strings.Contains(html, want) {
			t.Errorf("vstack lacks %s:\n%s", want, html)
		}
	}
}
