package toast

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestToastShowsItsTypeTitleAndDescription(t *testing.T) {
	html := Root("Saved").Description("All changes are stored.").TypeSuccess().Element().Render()
	for _, want := range []string{`class="gomix-toast"`, `role="status"`, `data-type="success"`, `data-duration="5000"`, `data-toast-type="success"`, `data-glyph="success"`, ">Saved<", ">All changes are stored.<"} {
		if !strings.Contains(html, want) {
			t.Errorf("toast lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "data-toast-close") || strings.Contains(html, "data-toast-action") {
		t.Errorf("plain toast has buttons:\n%s", html)
	}
}

func TestErrorAndLoadingToasts(t *testing.T) {
	if html := Root("Failed").TypeError().Element().Render(); !strings.Contains(html, `role="alert"`) {
		t.Errorf("error toast is not announced at once:\n%s", html)
	}
	html := Root("Uploading").TypeLoading().Element().Render()
	if !strings.Contains(html, `data-duration="0"`) || !strings.Contains(html, "gomix-spinner") || strings.Contains(html, `role="status" aria-label`) {
		t.Errorf("loading toast does not stay with a quiet spinner:\n%s", html)
	}
}

func TestActionsCloseAndDuration(t *testing.T) {
	html := Root("Deleted").Action("Undo", "undo-delete").Closable().Duration(8 * time.Second).Element().Render()
	for _, want := range []string{`data-toast-action="undo-delete"`, ">Undo<", "data-toast-close", `aria-label="Close"`, `data-duration="8000"`} {
		if !strings.Contains(html, want) {
			t.Errorf("toast lacks %s:\n%s", want, html)
		}
	}
	if html := Root("Pinned").Persistent().Element().Render(); !strings.Contains(html, `data-duration="0"`) {
		t.Errorf("persistent toast leaves:\n%s", html)
	}
}

func TestToasterIsALiveRegionWithATemplate(t *testing.T) {
	html := Toaster(Root("Welcome")).PlacementTop().Max(3).Element().Render()
	for _, want := range []string{"<section", `aria-label="Notifications"`, `aria-live="polite"`, `tabindex="-1"`, `data-placement="top"`,
		`x-data="gomixToaster({&#34;max&#34;:3})"`, `x-bind="region"`, "<template>", ">Welcome<"} {
		if !strings.Contains(html, want) {
			t.Errorf("toaster lacks %s:\n%s", want, html)
		}
	}
	for _, toastType := range types {
		if !strings.Contains(html, `data-toast-type="`+string(toastType)+`"`) {
			t.Errorf("template lacks the %s glyph", toastType)
		}
	}
	if script, err := behavior.Script(); err != nil || !strings.Contains(script, "gomixToaster") {
		t.Errorf("toaster script missing from the bundle (%v)", err)
	}
}

func TestTriggerCarriesTheToast(t *testing.T) {
	html := Trigger(button.Root(element.Text("Save")), Root("Saved").TypeSuccess()).Element().Render()
	want := `data-toast="{&#34;title&#34;:&#34;Saved&#34;,&#34;type&#34;:&#34;success&#34;,&#34;duration&#34;:5000}"`
	if !strings.Contains(html, want) {
		t.Errorf("trigger lacks %s:\n%s", want, html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	if long, short := Root("A").Type(TypeWarning).Element().Render(), Root("A").TypeWarning().Element().Render(); long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if long, short := Toaster().Placement(PlacementTopStart).Element().Render(), Toaster().PlacementTopStart().Element().Render(); long != short {
		t.Errorf("toaster shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	for _, want := range []string{"@starting-style", `[data-placement="top-start"]`, `[data-type=error]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestPageCSSSlidesToasts(t *testing.T) {
	page := Toaster(Root("Saved")).Element()
	all := checkCSS(t, []string{components.PageStyles(theme.Default, page.GetNode())})
	if !strings.Contains(all, `.gomix-toast[data-state="closed"]`) {
		t.Errorf("page CSS lacks the toast stylesheet:\n%s", all)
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

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, toasterData, toasterBinding); err != nil {
		t.Error(err)
	}
}
