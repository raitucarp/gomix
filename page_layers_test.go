package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// pageStyle returns the page's CSS as a browser applies it: each shared
// stylesheet the page links, then its own <style>, in the page's order.
func pageStyle(t *testing.T, body string) string {
	t.Helper()
	var css []string
	tokens := html.NewTokenizer(strings.NewReader(body))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			if len(css) == 0 {
				t.Fatalf("no stylesheet in page:\n%s", body)
			}
			return strings.Join(css, "\n")
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokens.Token()
			switch token.Data {
			case "link":
				if address := attributeValue(token, "href"); strings.HasPrefix(address, sharedAssetFolder) {
					sharedAssets.RLock()
					css = append(css, string(sharedAssets.byAddress[address].contents))
					sharedAssets.RUnlock()
				}
			case "style":
				if tokens.Next() == html.TextToken {
					css = append(css, tokens.Token().Data)
				}
			}
		}
	}
}

// attributeValue is the value of token's attribute named key.
func attributeValue(token html.Token, key string) string {
	for _, attribute := range token.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

// testStylerMarker is the attribute that makes testStyler contribute CSS.
const testStylerMarker = "data-test-styler"

func init() {
	components.RegisterPageStyler(func(t *theme.Theme, root *html.Node) string {
		for n := range root.Descendants() {
			for _, a := range n.Attr {
				if a.Key == testStylerMarker {
					return "@layer " + components.LayerRecipes + "{.from-styler{color:red}}"
				}
			}
		}
		return ""
	})
}

func TestWeb_PageStylesUseCascadeLayers(t *testing.T) {
	app := newApplication(Web(
		ResetStylesheets("https://example.test/reset.css"),
		PageAt("/", PageComponent(func(page *Page) components.IsComponent {
			el := element.Span().Element()
			el.AddAttribute(testStylerMarker, "")
			return el
		})),
	))

	body := get(t, app.getMuxRouter(), "/").Body.String()
	style := pageStyle(t, body)

	prelude := components.LayerOrder + `@import url("https://example.test/reset.css") layer(gomix.reset);`
	if !strings.HasPrefix(style, prelude) {
		t.Errorf("stylesheet must start with the layer order and reset import, got:\n%.200s", style)
	}
	if strings.Contains(body, `href="https://example.test/reset.css"`) {
		t.Error("reset stylesheet must not also be linked unlayered")
	}
	themeAt := strings.Index(style, ":root{")
	stylerAt := strings.Index(style, ".from-styler{color:red}")
	if themeAt < 0 || stylerAt < themeAt {
		t.Errorf("want theme variables, then page styler CSS:\n%s", style)
	}
}

func TestWeb_EveryPageHasTheUtilityBase(t *testing.T) {
	app := newApplication(Web(PageAt("/")))
	style := pageStyle(t, get(t, app.getMuxRouter(), "/").Body.String())
	if !strings.HasPrefix(style, components.LayerOrder) {
		t.Errorf("stylesheet must start with the layer order:\n%.300s", style)
	}
	// Border() sets only a width; it shows because of this rule.
	if !strings.Contains(style, "@layer gomix.reset{") || !strings.Contains(style, "border:0 solid") {
		t.Errorf("page lacks the utility base in the reset layer:\n%.300s", style)
	}
}
