package download_button

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestTextIsADataURLWithTheFileName(t *testing.T) {
	html := Root("notes.txt", element.Text("Download")).Text("hello").Element().Render()
	for _, want := range []string{"<a", `download="notes.txt"`, `href="data:text/plain;charset=utf-8;base64,aGVsbG8="`, "Download"} {
		if !strings.Contains(html, want) {
			t.Errorf("download button lacks %s:\n%s", want, html)
		}
	}
}

func TestURLAndMimeType(t *testing.T) {
	if html := Root("manual.pdf", element.Text("Manual")).URL("/files/manual.pdf").Element().Render(); !strings.Contains(html, `href="/files/manual.pdf"`) {
		t.Errorf("URL is not the link's address:\n%s", html)
	}
	html := Root("data.json").Data([]byte("{}")).MimeTypeJSON().Element().Render()
	if !strings.Contains(html, `href="data:application/json;base64,e30="`) {
		t.Errorf("mime type is not in the data URL:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("a.csv", element.Text("CSV")).Text("a,b").MimeType(MimeTypeCSV).Variant(Outline).Size(SizeLg).Palette(ui.PaletteTeal).Element().Render()
	short := Root("a.csv", element.Text("CSV")).Text("a,b").MimeTypeCSV().VariantOutline().SizeLarge().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestDisabledButtonDownloadsNothing(t *testing.T) {
	html := Root("a.txt", element.Text("Get")).Text("a").Disabled().Element().Render()
	if strings.Contains(html, "href") || !strings.Contains(html, `aria-disabled="true"`) {
		t.Errorf("disabled button still downloads:\n%s", html)
	}
}

func TestPageCSSIsValid(t *testing.T) {
	page := Root("a.txt", element.Text("Get")).Text("a").Element()
	all := checkCSS(t, []string{components.PageStyles(theme.Default, page.GetNode())})
	if !strings.Contains(all, "gomix-button") {
		t.Errorf("page CSS lacks the button recipe:\n%s", all)
	}
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration, and returns the rules joined.
func checkCSS(t *testing.T, rules []string) string {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, "infinity+") || strings.Contains(rule, "no-wrap") {
			t.Errorf("malformed value in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
	return strings.Join(rules, "\n")
}
