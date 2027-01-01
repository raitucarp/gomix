package card

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

// A card with a header and a footer but no body would set its text right
// against its actions; every size gives such a footer room above it.
func TestFooterAfterHeaderHasRoomAboveIt(t *testing.T) {
	html := Root(Header(Title(element.Text("Sourdough"))), Footer(element.Text("Reserve"))).Element().Render()
	header, footer := strings.Index(html, `data-part="header"`), strings.Index(html, `data-part="footer"`)
	if header < 0 || footer < header || !strings.Contains(html, `data-scope="card" data-part="footer"`) {
		t.Fatalf("the footer does not follow the header as a card part:\n%s", html)
	}
	rules := recipe.CSS(theme.Default)
	for _, size := range []string{"sm", "md", "lg"} {
		found := false
		for _, rule := range rules {
			if strings.Contains(rule, `.gomix-card__footer[data-size="`+size+`"]`) &&
				strings.Contains(rule, afterHeader) && strings.Contains(rule, "padding-top") {
				found = true
			}
		}
		if !found {
			t.Errorf("size %s gives a footer after the header no room above it", size)
		}
	}
}
