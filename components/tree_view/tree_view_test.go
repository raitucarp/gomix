package treeview

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func files() *RootComponent {
	return Root("files",
		Item("src", "src",
			Item("src/main.go", "main.go"),
			Item("src/routes.go", "routes.go"),
			Item("src/legacy.go", "legacy.go").Disabled(),
		),
		Item("go.mod", "go.mod"),
	)
}

func TestTreeFollowsTheTreePattern(t *testing.T) {
	html := files().Label("Project files").Element().Render()
	for _, want := range []string{
		`<ul class="gomix-tree-view__tree"`, `role="tree"`, `aria-labelledby="gomix-tree-view-files-label"`,
		`role="treeitem" data-value="src" data-label="src"`, `role="group"`,
		`aria-level="1" aria-setsize="2" aria-posinset="1"`, `aria-level="2" aria-setsize="3" aria-posinset="3"`,
		`aria-expanded="false"`, `data-branch=""`, `x-bind="tree"`, `x-bind="item"`, `x-bind="row"`,
		`x-bind="branchIndicator"`, `x-bind="group"`, `x-bind="hiddenInputs"`, `data-leaf=""`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tree lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `tabindex="0"`) != 1 {
		t.Errorf("tree does not keep exactly one item in the tab order:\n%s", html)
	}
}

func TestDefaultsRenderTheFirstPaint(t *testing.T) {
	html := files().DefaultExpanded("src").DefaultValue("src/routes.go").Element().Render()
	for _, want := range []string{
		`aria-expanded="true"`, `data-value="src/routes.go" data-label="routes.go" x-bind="item" aria-level="2" aria-setsize="3" aria-posinset="2" tabindex="0" aria-selected="true"`,
		`<input type="hidden" name="files" value="src/routes.go"/>`,
		`&#34;value&#34;:[&#34;src/routes.go&#34;]`, `&#34;expanded&#34;:[&#34;src&#34;]`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("tree lacks %s:\n%s", want, html)
		}
	}
	collapsed := files().DefaultValue("src/routes.go").Element().Render()
	if !strings.Contains(collapsed, `data-value="src" data-label="src" x-bind="item" data-branch="" aria-level="1" aria-setsize="2" aria-posinset="1" tabindex="0"`) {
		t.Errorf("a selection inside a closed branch takes the tab stop:\n%s", collapsed)
	}
}

func TestExpandAllOpensEveryBranch(t *testing.T) {
	html := files().ExpandAll().Element().Render()
	if strings.Contains(html, `aria-expanded="false"`) || strings.Contains(html, `role="group" hidden`) {
		t.Errorf("a branch stays closed:\n%s", html)
	}
}

func TestCheckboxesAreTriState(t *testing.T) {
	html := files().Checkboxes().DefaultChecked("src/main.go").Element().Render()
	for _, want := range []string{
		`aria-checked="mixed"`, `data-state="indeterminate"`, `aria-checked="true"`, `x-bind="checkbox"`,
		`<input type="hidden" name="files" value="src/main.go"/>`, `&#34;checkboxes&#34;:true`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("checkbox tree lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "aria-selected") {
		t.Errorf("checkbox tree also sets aria-selected:\n%s", html)
	}
	all := files().Checkboxes().DefaultChecked("src").Element().Render()
	if !strings.Contains(all, `data-value="src" data-label="src" x-bind="item" data-branch="" aria-level="1" aria-setsize="2" aria-posinset="1" tabindex="0" aria-expanded="false" aria-checked="true"`) ||
		strings.Contains(all, `value="src/legacy.go"/>`) {
		t.Errorf("checking a branch does not check its enabled items:\n%s", all)
	}
}

func TestMultipleMarksTheTree(t *testing.T) {
	html := files().Multiple().DefaultValue("go.mod", "src").Element().Render()
	for _, want := range []string{`aria-multiselectable="true"`, `&#34;multiple&#34;:true`, `value="go.mod"/>`, `value="src"/>`} {
		if !strings.Contains(html, want) {
			t.Errorf("multiple tree lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := files().Variant(Solid).Size(SizeXs).Palette(PaletteGreen).Element().Render()
	short := files().VariantSolid().SizeExtraSmall().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="xs"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixTreeView.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+treeViewData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+treeViewData.Name()+`", `+treeViewData.Name()+`)`) {
		t.Errorf("script does not define and register %s", treeViewData.Name())
	}
	for _, binding := range []RegisteredBinding{treeBinding, itemBinding, rowBinding, branchIndicatorBinding, checkboxBinding, groupBinding, hiddenInputsBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + binding.Name() + `: \{`).MatchString(source) {
			t.Errorf("script does not define the %s binding", binding.Name())
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(ThemeDefault) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, want := range []string{".gomix-tree-view__item-row", "[hidden]", `[data-state=checked]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
