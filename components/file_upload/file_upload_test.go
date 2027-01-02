package file_upload

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"html"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestNativeInputCarriesTheFiles(t *testing.T) {
	markup := render(Root().Name("attachments").Accept("image/*", ".pdf").MaximumFiles(5).Required())
	for _, want := range []string{
		`<input type="file" class="gomix-file-upload__input"`, `name="attachments"`, `accept="image/*,.pdf"`, `multiple`, `required`,
		`x-data="gomixFileUpload({"accept":["image/*",".pdf"],"maxFiles":5})"`, `x-bind="input"`, `x-bind="dropzone"`, `x-bind="itemGroup"`,
		`Drag and drop files here`, `aria-live="polite"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("file upload lacks %s:\n%s", want, markup)
		}
	}
}

func TestSingleFileIsTheDefault(t *testing.T) {
	markup := render(Root())
	if strings.Contains(markup, "multiple") || !strings.Contains(markup, `"maxFiles":1`) {
		t.Errorf("a file upload takes one file by default:\n%s", markup)
	}
	if !strings.Contains(render(Root().MaximumFiles(0)), "multiple") {
		t.Error("an unlimited file upload must let the picker choose several files")
	}
}

func TestLabelsPointAtTheInput(t *testing.T) {
	markup := render(Root(Label("Avatar"), Dropzone(), Trigger(), ItemGroup()).Name("avatar"))
	id := fieldId("avatar")
	if strings.Count(markup, `for="`+id+`"`) != 3 || !strings.Contains(markup, `id="`+id+`"`) {
		t.Errorf("labels do not point at %s:\n%s", id, markup)
	}
	custom := render(Root(Dropzone()).Id("picture").Name("avatar"))
	if !strings.Contains(custom, `for="picture"`) || !strings.Contains(custom, `id="picture"`) {
		t.Errorf("an explicit id must survive Name:\n%s", custom)
	}
}

func TestItemTemplateWaitsForTheScript(t *testing.T) {
	markup := render(Root(ItemGroup(), ClearTrigger()))
	for _, want := range []string{`<ul class="gomix-file-upload__item-group" data-scope="file-upload" data-part="item-group" hidden=""`, "<template", `data-part="item-preview-image" hidden=""`, `aria-label="Remove"`, `x-bind="itemDeleteTrigger"`, `x-bind="clearTrigger"`, ">Remove all</button>"} {
		if !strings.Contains(markup, want) {
			t.Errorf("file list lacks %s:\n%s", want, markup)
		}
	}
}

func TestOptionsReachTheScript(t *testing.T) {
	markup := render(Root().MaximumFileSize(5_000_000).MinimumFileSize(10).CaptureEnvironment())
	if !strings.Contains(markup, `"maxFileSize":5000000,"minFileSize":10`) || !strings.Contains(markup, `capture="environment"`) {
		t.Errorf("options missing:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().CaptureUser().PaletteGreen())
	short := render(Root().CaptureUser().PaletteGreen())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestDisabledAndInvalid(t *testing.T) {
	markup := render(Root().Disabled().Invalid())
	for _, want := range []string{" disabled", "data-disabled", `aria-invalid="true"`, "data-invalid"} {
		if !strings.Contains(markup, want) {
			t.Errorf("missing %s:\n%s", want, markup)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	var messages []behavior.ScriptMessage
	for _, said := range fileUploadMessages {
		messages = append(messages, said.message)
	}
	if err := behavior.CheckMessages(scripts, fileUploadData, messages...); err != nil {
		t.Error(err)
	}
	if err := behavior.CheckScript(scripts, fileUploadData, inputBinding, dropzoneBinding, itemGroupBinding, itemDeleteTriggerBinding, clearTriggerBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{"border-width:2px", "border-style:dashed", ".gomix-file-upload__dropzone[data-dragging]", ":where([data-enhanced]) .gomix-file-upload__input"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
	if strings.Contains(all, "overflow:overflow") {
		t.Error("a visually hidden part keeps an invalid overflow value")
	}
}

// render renders a component with its attributes unescaped, so JSON options
// read as written.
func render(component components.IsComponent) string {
	return html.UnescapeString(component.Element().RenderIn(i18n.English))
}

func assertValidCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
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
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
	}
}

func TestProgressNamesTheUploadBeforeItsFiles(t *testing.T) {
	html := Root().Name("photos").Progress().Progress().Element().Render()
	name := strings.Index(html, `name="gomix-upload-progress"`)
	input := strings.Index(html, `type="file"`)
	if name < 0 || input < 0 || name > input {
		t.Errorf("the upload's name does not come before its files:\n%s", html)
	}
	for _, want := range []string{`data-part="progress"`, "<progress", `&#34;progress&#34;:&#34;/gomix/upload-progress&#34;`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "<progress") != 1 {
		t.Errorf("Progress twice drew two bars:\n%s", html)
	}
}
