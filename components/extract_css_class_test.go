package components

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"golang.org/x/net/html"
)

// A class added after an element was styled, as a page styler adds one,
// must not drop the element's utility class.
func TestExtractCSSKeepsUtilityClassAfterAddedClass(t *testing.T) {
	pre := element.Pre(element.Text("x")).Element().Style(styles.RoundedLg())
	node := pre.GetNode()
	node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: "added"})
	ExtractCSS(Component(pre))
	var class string
	for _, attribute := range node.Attr {
		if attribute.Key == "class" {
			class = attribute.Val
		}
	}
	if !strings.Contains(class, "added") || !strings.Contains(class, "css-") {
		t.Errorf("class = %q, want both the added class and the utility class", class)
	}
}
