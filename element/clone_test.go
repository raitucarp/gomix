package element

import "testing"

func TestCloneCanJoinAnotherTree(t *testing.T) {
	original := P(Text("hello")).Element()
	original.AddAttribute("id", "greeting")
	Div(original)

	clone := original.Clone()
	Div(clone)
	clone.AddAttribute("id", "copy")

	if got := original.Render(); got != `<p id="greeting">hello</p>` {
		t.Errorf("original changed: %s", got)
	}
	if got := clone.Render(); got != `<p id="copy">hello</p>` {
		t.Errorf("clone = %s", got)
	}
}
