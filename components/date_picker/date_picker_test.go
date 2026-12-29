package datepicker

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func march(day int) time.Time { return time.Date(2026, time.March, day, 0, 0, 0, 0, time.UTC) }

func TestSinglePickerComposesInputAndCalendar(t *testing.T) {
	html := Root("departure").Label("Departure").Today(march(10)).DefaultValue(march(5)).Element().Render()
	for _, want := range []string{
		`role="group" aria-labelledby="gomix-date-picker-departure-label"`,
		`data-scope="date-input"`, `aria-label="Departure, date"`, `data-range-part="date"`,
		`popovertarget="gomix-date-picker-departure-content" aria-haspopup="dialog" aria-label="Choose a date"`,
		`id="gomix-date-picker-departure-content" popover="auto" role="dialog"`,
		`data-scope="calendar"`, `>March 2026</div>`, `data-date="2026-03-05"`,
		`<input type="hidden" name="departure" value="2026-03-05"`, `x-bind="hiddenInput"`, `x-bind="content"`, `x-bind="root"`,
		`gomixDatePicker({&#34;value&#34;:&#34;2026-03-05&#34;})`,
		`$gomixAnchor(&#34;bottom-start&#34;, &#34;gomix-date-picker-departure-control&#34;)`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("date picker lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `type="hidden" name=`) != 1 {
		t.Errorf("date picker submits more than its own value:\n%s", html)
	}
}

func TestRangePickerHasTwoInputsAndAnInterval(t *testing.T) {
	html := Root("stay").Today(march(1)).DefaultRange(march(12), march(9)).Element().Render()
	for _, want := range []string{
		`aria-label="Start date"`, `aria-label="End date"`, `data-range-part="start"`, `data-range-part="end"`,
		`aria-label="Choose dates"`, `data-mode="range"`,
		`<input type="hidden" name="stay" value="2026-03-09/2026-03-12"`,
		`gomixDatePicker({&#34;range&#34;:true,&#34;value&#34;:[&#34;2026-03-09&#34;,&#34;2026-03-12&#34;]})`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("range picker lacks %s:\n%s", want, html)
		}
	}
}

func TestPresetsAreButtons(t *testing.T) {
	html := Root("stay").Range().Today(march(1)).DefaultRange(march(7), march(8)).Presets(
		Preset{Label: "This weekend", Start: march(7), End: march(8)},
		Preset{Label: "Next week", Start: march(9), End: march(15)},
	).Element().Render()
	for _, want := range []string{
		`role="group" aria-label="Presets"`, `data-value="2026-03-07/2026-03-08" aria-pressed="true" x-bind="preset">This weekend</button>`,
		`data-value="2026-03-09/2026-03-15" aria-pressed="false"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("presets lack %s:\n%s", want, html)
		}
	}
}

func TestOptionsReachTheCalendarAndInputs(t *testing.T) {
	html := Root("visit").Today(march(1)).Min(march(2)).Max(march(30)).DisabledWeekdays(time.Sunday).
		Locale(CalendarGerman).Order(DayMonthYear).Disabled().Element().Render()
	for _, want := range []string{
		`&#34;min&#34;:&#34;2026-03-02&#34;`, `&#34;disabledWeekdays&#34;:[0]`, `>März 2026</div>`,
		`data-segment="day"`, `aria-disabled="true"`, `data-disabled=""`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("date picker lacks %s:\n%s", want, html)
		}
	}
	segments := regexp.MustCompile(`data-segment="([a-z]+)"`).FindAllStringSubmatch(html, -1)
	if len(segments) != 3 || segments[0][1] != "day" {
		t.Errorf("segments are in order %v", segments)
	}
	if !regexp.MustCompile(`aria-label="Choose a date" disabled=""`).MatchString(html) {
		t.Errorf("trigger is not disabled:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("visit").Today(march(1)).Variant(Subtle).Size(SizeLg).Palette(PalettePink).Placement(TopEnd).Order(YearMonthDay).Element().Render()
	short := Root("visit").Today(march(1)).VariantSubtle().SizeLarge().PalettePink().PlacementTopEnd().OrderYearMonthDay().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="pink"`, `data-placement="top-end"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixDatePicker.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+datePickerData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+datePickerData.Name()+`", `+datePickerData.Name()+`)`) {
		t.Errorf("script does not define and register %s", datePickerData.Name())
	}
	for _, binding := range []RegisteredBinding{rootBinding, contentBinding, presetBinding, hiddenInputBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + binding.Name() + `: \{`).MatchString(source) {
			t.Errorf("script does not define the %s binding", binding.Name())
		}
	}
	for _, event := range []string{"gomix-calendar-set", "gomix-calendar-focus", "gomix-date-input-set"} {
		if !strings.Contains(source, `"`+event+`"`) {
			t.Errorf("script does not send %s", event)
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
	for _, want := range []string{".gomix-date-picker__content", ":popover-open", `[aria-pressed=true]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
