package behavior

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/element"
)

func TestAnimationsReachOnlyPagesThatRenderTheComponent(t *testing.T) {
	RegisterAnimations("test-spinner", fstest.MapFS{
		"animations/spin.css": {Data: []byte("@keyframes test-spin {\n  to { rotate: 1turn; }\n}\n")},
	})
	defer delete(componentAnimations.css, "test-spinner")

	with := element.Div().Element()
	with.AddAttribute("data-scope", "test-spinner")
	page := element.Div(with).Element()
	css := animationStyles(nil, page.GetNode())
	if !strings.HasPrefix(css, "@layer gomix.recipes{") || !strings.Contains(css, "@keyframes test-spin") {
		t.Errorf("page with the component lacks its animations: %q", css)
	}
	if css := animationStyles(nil, element.Div().Element().GetNode()); css != "" {
		t.Errorf("page without the component got %q", css)
	}
}

func TestRegisterAnimationsMinifies(t *testing.T) {
	RegisterAnimations("test-fade", fstest.MapFS{
		"fade.css":  {Data: []byte("@keyframes test-fade {\n  from { opacity: 0; }\n}\n")},
		"notes.txt": {Data: []byte("not a stylesheet")},
	})
	defer delete(componentAnimations.css, "test-fade")
	if got := componentAnimations.css["test-fade"]; got != "@keyframes test-fade{from{opacity:0}}" {
		t.Errorf("animations = %q", got)
	}
}
