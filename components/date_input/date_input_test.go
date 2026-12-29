package dateinput

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var fifthOfMarch = time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC)

func TestNativeInputIsTheDefault(t *testing.T) {
	html := Root("birthday").Label("Birthday").DefaultValue(fifthOfMarch).
		Min(time.Date(1900, time.January, 1, 0, 0, 0, 0, time.UTC)).Required().Element().Render()
	for _, want := range []string{
		`<label class="gomix-date-input__label" data-scope="date-input" data-part="label" id="gomix-date-input-birthday-label" for="gomix-date-input-birthday">Birthday</label>`,
		`type="date" name="birthday"`, `id="gomix-date-input-birthday"`, `value="2026-03-05"`, `min="1900-01-01"`, `required=""`, `data-mode="native"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("date input lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "x-data") {
		t.Errorf("native date input carries a behaviour:\n%s", html)
	}
}

func TestSegmentsAreSpinButtonsInOrder(t *testing.T) {
	html := Root("birthday").Label("Birthday").Order(DayMonthYear).Separator(".").DefaultValue(fifthOfMarch).Element().Render()
	order := regexp.MustCompile(`data-segment="([a-z]+)"`).FindAllStringSubmatch(html, -1)
	if len(order) != 3 || order[0][1] != "day" || order[1][1] != "month" || order[2][1] != "year" {
		t.Errorf("segments are in order %v", order)
	}
	for _, want := range []string{
		`role="group" aria-labelledby="gomix-date-input-birthday-label"`, `role="spinbutton"`,
		`aria-label="Day" aria-valuemin="1" aria-valuemax="31" inputmode="numeric" aria-valuenow="5" aria-valuetext="5" tabindex="0"`,
		`>05</span>`, `>03</span>`, `>2026</span>`, `>.</span>`,
		`<input type="hidden" name="birthday" value="2026-03-05"`, `x-bind="segment"`, `x-bind="hiddenInput"`, `x-bind="root"`,
		`gomixDateInput({&#34;value&#34;:&#34;2026-03-05&#34;`, `data-mode="segmented"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("segmented date input lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `for="gomix-date-input-birthday"`) {
		t.Error("label points at the segments' group, which is not labelable")
	}
}

func TestEmptySegmentsShowPlaceholders(t *testing.T) {
	html := Root("start").Segmented().Element().Render()
	for _, want := range []string{`aria-valuetext="Empty"`, "data-placeholder-shown", ">mm</span>", ">dd</span>", ">yyyy</span>", `value=""`} {
		if !strings.Contains(html, want) {
			t.Errorf("empty date input lacks %s:\n%s", want, html)
		}
	}
}

func TestDisabledSegmentsLeaveTheTabOrder(t *testing.T) {
	html := Root("start").Segmented().DefaultValue(fifthOfMarch).Disabled().Element().Render()
	if strings.Contains(html, "tabindex") || !strings.Contains(html, `aria-disabled="true"`) || !strings.Contains(html, `value="2026-03-05" x-bind="hiddenInput" disabled=""`) &&
		!strings.Contains(html, `disabled="" x-bind="hiddenInput"`) {
		t.Errorf("disabled date input is still usable:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("start").Order(YearMonthDay).Variant(Flushed).Size(SizeLg).Palette(PaletteCyan).Element().Render()
	short := Root("start").OrderYearMonthDay().VariantFlushed().SizeLarge().PaletteCyan().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="flushed"`, `data-size="lg"`, `data-palette="cyan"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixDateInput.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+dateInputData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+dateInputData.Name()+`", `+dateInputData.Name()+`)`) {
		t.Errorf("script does not define and register %s", dateInputData.Name())
	}
	for _, binding := range []RegisteredBinding{rootBinding, segmentBinding, hiddenInputBinding} {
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
	for _, want := range []string{".gomix-date-input__segment", ":focus-within", `[data-variant="flushed"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestEmbeddedInputIsNamedButNotSubmitted(t *testing.T) {
	html := Root("start").Segmented().AccessibleName("Start date").Unsubmitted().Element().Render()
	if !strings.Contains(html, `aria-label="Start date"`) || strings.Contains(html, `name="start"`) {
		t.Errorf("embedded date input is unnamed or submitted:\n%s", html)
	}
}
