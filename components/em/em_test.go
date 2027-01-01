package em

import (
	"github.com/raitucarp/gomix/element"
	"testing"
)

func TestRendersAnEmElement(t *testing.T) {
	want := `<em class="gomix-em" data-scope="em" data-part="root">once</em>`
	if html := Root(element.Text("once")).Element().Render(); html != want {
		t.Errorf("got  %s\nwant %s", html, want)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t, ".gomix-em{", "font-style:italic")
}
