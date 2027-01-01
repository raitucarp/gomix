package calendar

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func date(month time.Month, number int) time.Time {
	return time.Date(2026, month, number, 0, 0, 0, 0, time.UTC)
}

func march() *RootComponent {
	return Root("departure").Today(date(time.March, 10)).Month(2026, time.March)
}

var dates = regexp.MustCompile(`data-date="([0-9-]+)"`)

func shownDates(html string) []string {
	var found []string
	for _, match := range dates.FindAllStringSubmatch(html, -1) {
		found = append(found, match[1])
	}
	return found
}

func TestGridShowsSixWeeksFromTheFirstDayOfWeek(t *testing.T) {
	for _, test := range []struct {
		first time.Weekday
		start string
	}{
		{time.Sunday, "2026-03-01"},
		{time.Monday, "2026-02-23"},
		{time.Saturday, "2026-02-28"},
		{time.Wednesday, "2026-02-25"},
	} {
		html := march().FirstDayOfWeek(test.first).Element().RenderIn(i18n.English)
		shown := shownDates(html)
		if len(shown) != 42 || shown[0] != test.start {
			t.Errorf("weeks starting %s: %d days from %v, want 42 from %s", test.first, len(shown), shown[:1], test.start)
		}
		weekdays := regexp.MustCompile(`abbr="([A-Za-z]+)"`).FindStringSubmatch(html)
		if weekdays == nil || weekdays[1] != test.first.String() {
			t.Errorf("weeks starting %s: first column is %v", test.first, weekdays)
		}
	}
}

func TestGridFollowsTheGridPattern(t *testing.T) {
	html := march().DefaultValue(date(time.March, 5)).Element().RenderIn(i18n.English)
	for _, want := range []string{
		`<table class="gomix-calendar__grid"`, `role="grid"`, `aria-labelledby="gomix-calendar-departure-heading"`,
		`aria-live="polite" x-bind="heading">March 2026</div>`, `<th class="gomix-calendar__weekday" data-scope="calendar" data-part="weekday" scope="col" abbr="Sunday">Su</th>`,
		`role="gridcell" data-index="4" x-bind="cell" aria-selected="true"`,
		`aria-label="Thursday, 5 March 2026" tabindex="0" data-selected=""`,
		`aria-current="date" data-today=""`, `aria-label="Previous month"`, `aria-label="Next month"`,
		`<input type="hidden" name="departure" value="2026-03-05"/>`,
		`&#34;value&#34;:&#34;2026-03-05&#34;`, `&#34;month&#34;:&#34;2026-03&#34;`, `&#34;today&#34;:&#34;2026-03-10&#34;`,
		`x-bind="root"`, `x-bind="previous"`, `x-bind="next"`, `x-bind="day"`, `x-bind="hiddenInputs"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("calendar lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `tabindex="0"`) != 1 {
		t.Errorf("calendar does not keep exactly one day in the tab order")
	}
}

func TestOutsideDaysAreMarked(t *testing.T) {
	html := march().FirstDayOfWeek(time.Monday).Element().RenderIn(i18n.English)
	if !strings.Contains(html, `data-date="2026-02-23" aria-label="Monday, 23 February 2026" tabindex="-1" data-outside-month=""`) {
		t.Errorf("a February day is not marked outside the month:\n%s", html)
	}
	if !strings.Contains(march().HideOutsideDays().Element().RenderIn(i18n.English), "data-hide-outside-days") {
		t.Error("HideOutsideDays does not mark the root")
	}
}

func TestDisabledDaysCannotBeChosen(t *testing.T) {
	html := march().Min(date(time.March, 3)).Max(date(time.March, 28)).
		DisabledWeekdays(time.Sunday).DisabledDates(date(time.March, 17)).Element().RenderIn(i18n.English)
	for _, disabled := range []string{"2026-03-02", "2026-03-29", "2026-03-08", "2026-03-17"} {
		if !regexp.MustCompile(`data-date="` + disabled + `"[^>]*aria-disabled="true"`).MatchString(html) {
			t.Errorf("%s is not disabled", disabled)
		}
	}
	if regexp.MustCompile(`data-date="2026-03-16"[^>]*aria-disabled`).MatchString(html) {
		t.Error("an allowed day is disabled")
	}
	if !regexp.MustCompile(`aria-label="Previous month" x-bind="previous" disabled=""`).MatchString(html) ||
		!regexp.MustCompile(`aria-label="Next month" x-bind="next" disabled=""`).MatchString(html) {
		t.Errorf("month buttons beyond min and max are not disabled:\n%s", html)
	}
	for _, want := range []string{`&#34;min&#34;:&#34;2026-03-03&#34;`, `&#34;disabledDates&#34;:[&#34;2026-03-17&#34;]`, `&#34;disabledWeekdays&#34;:[0]`} {
		if !strings.Contains(html, want) {
			t.Errorf("behaviour lacks %s", want)
		}
	}
}

func TestRangeSubmitsAnInterval(t *testing.T) {
	html := march().DefaultRange(date(time.March, 12), date(time.March, 9)).Element().RenderIn(i18n.English)
	for _, want := range []string{
		`aria-multiselectable="true"`, `data-mode="range"`,
		`<input type="hidden" name="departure" value="2026-03-09/2026-03-12"/>`,
		`&#34;range&#34;:true,&#34;value&#34;:[&#34;2026-03-09&#34;,&#34;2026-03-12&#34;]`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("range calendar lacks %s:\n%s", want, html)
		}
	}
	for _, pattern := range []string{
		`data-date="2026-03-09"[^>]*data-range-start=""`, `data-date="2026-03-12"[^>]*data-range-end=""`,
		`data-date="2026-03-10"[^>]*data-in-range=""`,
	} {
		if !regexp.MustCompile(pattern).MatchString(html) {
			t.Errorf("range calendar does not match %s", pattern)
		}
	}
}

func TestLocaleNamesMonthsAndWeekdays(t *testing.T) {
	html := march().Locale(German).Element().RenderIn(i18n.English)
	for _, want := range []string{">März 2026</div>", `abbr="Montag">Mo</th>`, `aria-label="Donnerstag, 5. März 2026"`, `data-date="2026-02-23"`} {
		if !strings.Contains(html, want) {
			t.Errorf("German calendar lacks %s", want)
		}
	}
	if English.Months[0] != "January" || English.ShortWeekdays[1] != "Mo" || English.FirstDayOfWeek != time.Sunday {
		t.Errorf("English locale is %+v", English)
	}
}

func TestChosenDateShowsItsMonth(t *testing.T) {
	html := Root("return").Today(date(time.March, 10)).DefaultValue(date(time.July, 4)).Element().RenderIn(i18n.English)
	if !strings.Contains(html, ">July 2026</div>") {
		t.Errorf("calendar does not show the chosen month:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := march().Variant(Outline).Size(SizeLg).Palette(ui.PaletteOrange).Element().RenderIn(i18n.English)
	short := march().VariantOutline().SizeLarge().PaletteOrange().Element().RenderIn(i18n.English)
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="outline"`, `data-size="lg"`, `data-palette="orange"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	if err := behavior.CheckScript(scripts, calendarData, rootBinding, previousBinding, nextBinding, headingBinding, cellBinding, dayBinding, hiddenInputsBinding); err != nil {
		t.Error(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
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
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-calendar__day", "[data-hide-outside-days]", `[data-variant="outline"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestUnsubmittedCalendarHasNoHiddenInput(t *testing.T) {
	html := march().DefaultValue(date(time.March, 5)).Unsubmitted().Element().RenderIn(i18n.English)
	if strings.Contains(html, `type="hidden"`) || strings.Contains(html, `x-bind="hiddenInputs"`) {
		t.Errorf("unsubmitted calendar still submits:\n%s", html)
	}
}

func TestDayStatesRenderInAFixedOrder(t *testing.T) {
	first := march().DefaultRange(date(time.March, 9), date(time.March, 12)).Element().RenderIn(i18n.English)
	for range 30 {
		if html := march().DefaultRange(date(time.March, 9), date(time.March, 12)).Element().RenderIn(i18n.English); html != first {
			t.Fatal("a range calendar renders differently from one render to the next")
		}
	}
	if !strings.Contains(first, `data-selected="" data-range-start="" data-in-range=""`) {
		t.Errorf("range start does not list its states in order:\n%s", first)
	}
}
