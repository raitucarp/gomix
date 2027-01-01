package toggle_tip

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// TestStaysInsideAParagraph parses a sentence holding a toggle tip as a
// browser does: a div inside a paragraph would end the paragraph early,
// leaving the rest of the sentence outside it.
func TestStaysInsideAParagraph(t *testing.T) {
	sentence := element.P(element.Text("Storage "), Root("storage-tip", Trigger(), Content(element.Text("Storage is shared by all your devices."))), element.Text(", 10 December.")).Element().Render()
	document, err := html.Parse(strings.NewReader(sentence))
	if err != nil {
		t.Fatal(err)
	}
	paragraphs := 0
	var last *html.Node
	for node := range document.Descendants() {
		if node.Type == html.ElementNode && node.Data == "p" {
			paragraphs++
		}
		if node.Type == html.TextNode && strings.Contains(node.Data, "10 December") {
			last = node
		}
	}
	if paragraphs != 1 {
		t.Errorf("the sentence became %d paragraphs in\n%s", paragraphs, sentence)
	}
	inside := false
	for parent := last; parent != nil; parent = parent.Parent {
		inside = inside || parent.Data == "p"
	}
	if !inside {
		t.Errorf("the end of the sentence fell out of the paragraph in\n%s", sentence)
	}
}
